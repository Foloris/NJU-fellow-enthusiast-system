package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/service"
	"github.com/gorilla/websocket"
)

// inMemoryBus connects multiple InMemoryBroker endpoints, mimicking Redis
// Pub/Sub fan-out between independent hub instances.
type inMemoryBus struct {
	mu    sync.RWMutex
	peers map[*InMemoryBroker]struct{}
}

// InMemoryBroker is an in-process Broker implementation for tests.
type InMemoryBroker struct {
	bus       *inMemoryBus
	mu        sync.RWMutex
	handler   func([]byte)
	closed    chan struct{}
	closeOnce sync.Once
}

func NewInMemoryBroker() *InMemoryBroker {
	return (&inMemoryBus{peers: make(map[*InMemoryBroker]struct{})}).newEndpoint()
}

// NewPeer creates another endpoint on the same bus, like a second app instance
// connecting to the same Redis server.
func (b *InMemoryBroker) NewPeer() *InMemoryBroker { return b.bus.newEndpoint() }

func (bus *inMemoryBus) newEndpoint() *InMemoryBroker {
	endpoint := &InMemoryBroker{bus: bus, closed: make(chan struct{})}
	bus.mu.Lock()
	bus.peers[endpoint] = struct{}{}
	bus.mu.Unlock()
	return endpoint
}

func (bus *inMemoryBus) subscriberCount() int {
	bus.mu.RLock()
	defer bus.mu.RUnlock()
	count := 0
	for peer := range bus.peers {
		peer.mu.RLock()
		if peer.handler != nil {
			count++
		}
		peer.mu.RUnlock()
	}
	return count
}

func (b *InMemoryBroker) Publish(ctx context.Context, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.bus.mu.RLock()
	peers := make([]*InMemoryBroker, 0, len(b.bus.peers))
	for peer := range b.bus.peers {
		peers = append(peers, peer)
	}
	b.bus.mu.RUnlock()
	copied := append([]byte(nil), payload...)
	for _, peer := range peers {
		peer.mu.RLock()
		handler := peer.handler
		select {
		case <-peer.closed:
			handler = nil
		default:
		}
		peer.mu.RUnlock()
		if handler != nil {
			handler(copied)
		}
	}
	return nil
}

func (b *InMemoryBroker) Subscribe(ctx context.Context, handler func(payload []byte)) error {
	b.mu.Lock()
	b.handler = handler
	b.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil
	case <-b.closed:
		return nil
	}
}

func (b *InMemoryBroker) Close() error {
	b.closeOnce.Do(func() {
		close(b.closed)
		b.mu.Lock()
		b.handler = nil
		b.mu.Unlock()
		b.bus.mu.Lock()
		delete(b.bus.peers, b)
		b.bus.mu.Unlock()
	})
	return nil
}

func waitForSubscribers(t *testing.T, broker *InMemoryBroker, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if broker.bus.subscriberCount() >= want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d broker subscribers, got %d", want, broker.bus.subscriberCount())
}

func dialTestHub(t *testing.T, hub *Hub, user int64) *websocket.Conn {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = hub.Serve(w, r, user)
	}))
	t.Cleanup(server.Close)
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial hub: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, hello, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read connected frame: %v", err)
	}
	if !strings.Contains(string(hello), "connected") {
		t.Fatalf("unexpected handshake frame: %s", hello)
	}
	return conn
}

func readEvent(t *testing.T, conn *websocket.Conn) service.Event {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read event: %v", err)
	}
	var event service.Event
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("decode event %q: %v", data, err)
	}
	return event
}

func assertNoMessage(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
	if _, data, err := conn.ReadMessage(); err == nil {
		t.Fatalf("unexpected duplicate/extra message: %s", data)
	}
}

func TestHubCrossInstancePublishAndDisconnect(t *testing.T) {
	brokerA := NewInMemoryBroker()
	brokerB := brokerA.NewPeer()
	hubA := NewWithBroker(brokerA)
	hubB := NewWithBroker(brokerB)
	t.Cleanup(func() {
		hubA.Close()
		hubB.Close()
	})
	waitForSubscribers(t, brokerA, 2)

	connUser1 := dialTestHub(t, hubA, 1)
	connUser2OnB := dialTestHub(t, hubB, 2)
	connUser2OnA := dialTestHub(t, hubA, 2)

	event := service.Event{
		Type:           "message",
		ConversationID: 42,
		Message:        &model.Message{ID: 99, Type: "text", Content: "跨实例消息"},
	}
	hubA.Publish([]int64{2}, event)

	// User 2 on hubB receives the full event through the broker.
	got := readEvent(t, connUser2OnB)
	if got.Type != "message" || got.ConversationID != 42 || got.Message == nil ||
		got.Message.ID != 99 || got.Message.Content != "跨实例消息" {
		t.Fatalf("unexpected event on hubB: %+v", got)
	}
	// User 2 connected to hubA receives the local delivery once.
	gotLocal := readEvent(t, connUser2OnA)
	if gotLocal.Type != "message" || gotLocal.ConversationID != 42 || gotLocal.Message == nil || gotLocal.Message.ID != 99 {
		t.Fatalf("unexpected local event on hubA: %+v", gotLocal)
	}
	// Origin filtering must prevent duplicate delivery on both instances, and
	// user 1 must not receive an event addressed to user 2.
	assertNoMessage(t, connUser2OnB)
	assertNoMessage(t, connUser2OnA)
	assertNoMessage(t, connUser1)

	// Disconnect on hubA reaches user 2 connected to hubB.
	connUser2OnBDisconnect := dialTestHub(t, hubB, 2)
	hubA.Disconnect(2)
	_ = connUser2OnBDisconnect.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := connUser2OnBDisconnect.ReadMessage(); err == nil {
		t.Fatal("user 2 on hubB should have been disconnected by hubA.Disconnect")
	}
}

func TestNewHubSingleInstanceBehaviorUnchanged(t *testing.T) {
	hub := New()
	defer hub.Close()
	conn := dialTestHub(t, hub, 3)

	hub.Publish([]int64{3}, service.Event{Type: "notification"})
	got := readEvent(t, conn)
	if got.Type != "notification" {
		t.Fatalf("unexpected event: %+v", got)
	}

	hub.Disconnect(3)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("local disconnect should close the connection")
	}
}

func TestRedisBrokerCrossInstancePubSub(t *testing.T) {
	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr == "" {
		t.Skip("REDIS_ADDR not set; skipping real Redis Pub/Sub integration test")
	}
	password := os.Getenv("REDIS_PASSWORD")
	db := 0
	if raw := strings.TrimSpace(os.Getenv("REDIS_DB")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			db = parsed
		}
	}
	channel := fmt.Sprintf("campus:ws:test:%d", time.Now().UnixNano())
	hubA := NewWithBroker(NewRedisBrokerChannel(addr, password, db, channel))
	hubB := NewWithBroker(NewRedisBrokerChannel(addr, password, db, channel))
	defer hubA.Close()
	defer hubB.Close()
	time.Sleep(500 * time.Millisecond)

	connA := dialTestHub(t, hubA, 201)
	connB := dialTestHub(t, hubB, 202)
	defer connA.Close()
	defer connB.Close()

	hubA.Publish([]int64{202}, service.Event{Type: "notification", ReaderID: 7})
	got := readEvent(t, connB)
	if got.Type != "notification" || got.ReaderID != 7 {
		t.Fatalf("unexpected event over Redis Pub/Sub: %+v", got)
	}
}
