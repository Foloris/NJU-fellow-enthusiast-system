package realtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"campus-fellow/server/internal/service"
	"github.com/gorilla/websocket"
)

// Broker abstracts cross-instance broadcasting (Redis Pub/Sub in production,
// an in-memory implementation in tests). Subscribe blocks until ctx is
// cancelled or an unrecoverable error occurs; callers may retry on error.
type Broker interface {
	Publish(ctx context.Context, payload []byte) error
	Subscribe(ctx context.Context, handler func(payload []byte)) error
	Close() error
}

// wireMessage is the JSON envelope exchanged between instances.
// Origin identifies the publishing instance so that a hub ignores its own
// looped-back messages and never delivers twice.
type wireMessage struct {
	Origin string        `json:"origin"`
	Users  []int64       `json:"users,omitempty"`
	Action string        `json:"action"`
	Event  service.Event `json:"event,omitempty"`
}

type client struct {
	connection *websocket.Conn
	send       chan []byte
	done       chan struct{}
	once       sync.Once
}

func (c *client) close() { c.once.Do(func() { close(c.done); c.connection.Close() }) }

type Hub struct {
	mu         sync.RWMutex
	clients    map[int64]map[*client]struct{}
	closed     bool
	instanceID string
	broker     Broker
	cancel     context.CancelFunc
	subDone    chan struct{}
	closeOnce  sync.Once
}

// New keeps the original single-instance, in-memory behaviour.
func New() *Hub { return &Hub{clients: make(map[int64]map[*client]struct{})} }

// NewWithBroker creates a hub that additionally broadcasts Publish and
// Disconnect calls to other instances through broker. A nil broker is
// equivalent to New().
func NewWithBroker(broker Broker) *Hub {
	if broker == nil {
		return New()
	}
	ctx, cancel := context.WithCancel(context.Background())
	h := &Hub{
		clients:    make(map[int64]map[*client]struct{}),
		instanceID: newInstanceID(),
		broker:     broker,
		cancel:     cancel,
		subDone:    make(chan struct{}),
	}
	go h.subscribeLoop(ctx, broker)
	return h
}

func newInstanceID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err == nil {
		return hex.EncodeToString(buf)
	}
	return strconv.FormatInt(time.Now().UnixNano(), 16)
}

func (h *Hub) subscribeLoop(ctx context.Context, broker Broker) {
	defer close(h.subDone)
	for {
		err := broker.Subscribe(ctx, h.handleWire)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.Warn("realtime: broker subscription failed; retrying", "error", err)
		} else {
			slog.Warn("realtime: broker subscription ended; retrying")
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (h *Hub) handleWire(payload []byte) {
	var message wireMessage
	if err := json.Unmarshal(payload, &message); err != nil {
		slog.Warn("realtime: invalid broker payload", "error", err)
		return
	}
	if message.Origin == h.instanceID {
		return
	}
	switch message.Action {
	case "event":
		if len(message.Users) == 0 {
			return
		}
		h.deliver(message.Users, message.Event)
	case "disconnect":
		for _, id := range message.Users {
			h.disconnectLocal(id)
		}
	default:
		slog.Warn("realtime: unknown broker action", "action", message.Action)
	}
}

func (h *Hub) Publish(users []int64, event service.Event) {
	h.deliver(users, event)
	if h.broker == nil || len(users) == 0 {
		return
	}
	payload, err := json.Marshal(wireMessage{Origin: h.instanceID, Users: users, Action: "event", Event: event})
	if err != nil {
		return
	}
	h.publishToBroker(payload)
}

func (h *Hub) deliver(users []int64, event service.Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.deliverRaw(users, data)
}

func (h *Hub) deliverRaw(users []int64, data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range users {
		for c := range h.clients[id] {
			select {
			case c.send <- data:
			case <-c.done:
			default:
				c.close()
			}
		}
	}
}

func (h *Hub) publishToBroker(payload []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := h.broker.Publish(ctx, payload); err != nil {
		slog.Warn("realtime: broker publish failed", "error", err)
	}
}

func (h *Hub) Disconnect(user int64) {
	h.disconnectLocal(user)
	if h.broker == nil {
		return
	}
	payload, err := json.Marshal(wireMessage{Origin: h.instanceID, Users: []int64{user}, Action: "disconnect"})
	if err != nil {
		return
	}
	h.publishToBroker(payload)
}

func (h *Hub) disconnectLocal(user int64) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[user] {
		c.close()
	}
}

func (h *Hub) Close() {
	h.mu.Lock()
	h.closed = true
	for _, clients := range h.clients {
		for c := range clients {
			c.close()
		}
	}
	h.mu.Unlock()
	if h.broker == nil {
		return
	}
	h.closeOnce.Do(func() {
		if h.cancel != nil {
			h.cancel()
		}
		if err := h.broker.Close(); err != nil {
			slog.Warn("realtime: broker close failed", "error", err)
		}
		if h.subDone != nil {
			select {
			case <-h.subDone:
			case <-time.After(2 * time.Second):
			}
		}
	})
}

func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, user int64) error {
	upgrader := websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
	connection, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return err
	}
	c := &client{connection: connection, send: make(chan []byte, 64), done: make(chan struct{})}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		c.close()
		return nil
	}
	if h.clients[user] == nil {
		h.clients[user] = make(map[*client]struct{})
	}
	h.clients[user][c] = struct{}{}
	h.mu.Unlock()
	c.send <- []byte(`{"type":"connected"}`)
	go func() {
		defer c.close()
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-c.done:
				return
			case data := <-c.send:
				connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if connection.WriteMessage(websocket.TextMessage, data) != nil {
					return
				}
			case <-ticker.C:
				connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if connection.WriteMessage(websocket.PingMessage, nil) != nil {
					return
				}
			}
		}
	}()
	connection.SetReadLimit(4096)
	connection.SetReadDeadline(time.Now().Add(60 * time.Second))
	connection.SetPongHandler(func(string) error { return connection.SetReadDeadline(time.Now().Add(60 * time.Second)) })
	defer func() {
		c.close()
		h.mu.Lock()
		delete(h.clients[user], c)
		if len(h.clients[user]) == 0 {
			delete(h.clients, user)
		}
		h.mu.Unlock()
	}()
	for {
		if _, _, err := connection.ReadMessage(); err != nil {
			return nil
		}
	}
}
