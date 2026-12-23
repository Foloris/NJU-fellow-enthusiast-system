package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cmd := flag.String("cmd", "", "benchmark command: seed | explain | http | ws-scale | ws-conn")
	dsn := flag.String("dsn", "", "MySQL DSN (for seed / explain)")
	targetURL := flag.String("url", "", "HTTP or WebSocket target URL (for http / ws-conn)")
	cookie := flag.String("cookie", "", "Cookie header value, e.g. campus_token=...")
	concurrency := flag.Int("concurrency", 50, "HTTP worker concurrency")
	duration := flag.Duration("duration", 15*time.Second, "HTTP load test duration")
	warmup := flag.Duration("warmup", 2*time.Second, "HTTP warmup duration")
	users := flag.Int("users", 200, "number of benchmark users to seed")
	posts := flag.Int("posts", 10000, "number of mate_posts to seed")
	apps := flag.Int("apps", 30000, "number of applications to seed")
	favs := flag.Int("favs", 20000, "number of mate_favorites to seed")
	msgs := flag.Int("msgs", 100000, "number of messages to seed")
	dropIdx := flag.Bool("drop-v10", false, "explain: temporarily evaluate without v10 indexes")
	url1 := flag.String("url1", "", "ws-scale: instance 1 base HTTP URL, e.g. http://127.0.0.1:13001")
	url2 := flag.String("url2", "", "ws-scale: instance 2 base HTTP URL, e.g. http://127.0.0.1:13002")
	token1 := flag.String("token1", "", "ws-scale: user A JWT token (connected to url1)")
	token2 := flag.String("token2", "", "ws-scale: user B JWT token (connected to url2)")
	convID := flag.Int64("conv-id", 0, "ws-scale: conversation ID shared by user A and user B")
	wsCount := flag.Int("count", 20, "ws-scale: number of messages sent each direction")
	conns := flag.Int("conns", 500, "ws-conn: simultaneous WebSocket connections")
	hold := flag.Duration("hold", 5*time.Second, "ws-conn: duration to hold connections open")
	flag.Parse()

	var err error
	switch *cmd {
	case "seed":
		err = runSeed(*dsn, *users, *posts, *apps, *favs, *msgs)
	case "explain":
		err = runExplain(*dsn, *dropIdx)
	case "http":
		err = runHTTP(*targetURL, *cookie, *concurrency, *duration, *warmup)
	case "ws-scale":
		err = runWSScale(*url1, *url2, *token1, *token2, *convID, *wsCount)
	case "ws-conn":
		err = runWSConn(*targetURL, *cookie, *conns, *hold)
	default:
		fmt.Fprintln(os.Stderr, "usage: bench -cmd <seed|explain|http|ws-scale|ws-conn> [flags]")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "bench %s failed: %v\n", *cmd, err)
		os.Exit(1)
	}
}

func openDB(dsn string) (*sql.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("-dsn is required")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func runSeed(dsn string, numUsers, numPosts, numApps, numFavs, numMsgs int) error {
	start := time.Now()
	db, err := openDB(dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()

	hash, err := bcrypt.GenerateFromPassword([]byte("BenchPass123!"), bcrypt.MinCost)
	if err != nil {
		return err
	}
	passHash := string(hash)

	// 1. Users
	var userIDs []int64
	if err := batchInsert(ctx, db, 100, numUsers, func(from, to int) (string, []any) {
		var b strings.Builder
		b.WriteString("INSERT IGNORE INTO users(username, password_hash, nickname, role, status, token_version) VALUES ")
		args := make([]any, 0, (to-from)*6)
		for i := from; i < to; i++ {
			if i > from {
				b.WriteByte(',')
			}
			b.WriteString("(?,?,?,?,?,1)")
			args = append(args, fmt.Sprintf("bench_u%04d", i), passHash, fmt.Sprintf("压测用户%d", i), "user", "active")
		}
		return b.String(), args
	}); err != nil {
		return fmt.Errorf("seed users: %w", err)
	}
	rows, err := db.QueryContext(ctx, "SELECT id FROM users WHERE username LIKE 'bench_u%' ORDER BY id LIMIT ?", numUsers)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		userIDs = append(userIDs, id)
	}
	rows.Close()
	if len(userIDs) < 2 {
		return fmt.Errorf("expected at least 2 bench users, got %d", len(userIDs))
	}
	fmt.Printf("seeded users: %d\n", len(userIDs))

	// 2. Mate posts
	campuses := []string{"仙林", "鼓楼", "浦口", "苏州", "校外"}
	tagSets := []string{
		`["徒步","户外","周末"]`,
		`["羽毛球","运动"]`,
		`["自习","考研","长期"]`,
		`["摄影","扫街"]`,
		`["桌游","社交"]`,
		`["跑步","夜跑"]`,
	}
	baseTime := time.Now().UTC().Add(-90 * 24 * time.Hour)
	if err := batchInsert(ctx, db, 500, numPosts, func(from, to int) (string, []any) {
		var b strings.Builder
		b.WriteString("INSERT INTO mate_posts(author_id, title, tags, details, location, campus, capacity, contact, duration, is_long_term, event_start_at, event_end_at, status, created_at, updated_at) VALUES ")
		args := make([]any, 0, (to-from)*15)
		for i := from; i < to; i++ {
			if i > from {
				b.WriteByte(',')
			}
			b.WriteString("(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)")
			author := userIDs[i%len(userIDs)]
			campus := campuses[i%len(campuses)]
			tags := tagSets[i%len(tagSets)]
			created := baseTime.Add(time.Duration(i) * (90 * 24 * time.Hour) / time.Duration(max(numPosts, 1)))
			eventStart := created.Add(48 * time.Hour)
			eventEnd := eventStart.Add(3 * time.Hour)
			status := "published"
			if i%20 == 0 {
				status = "removed"
			}
			longTerm := 0
			if i%6 == 2 {
				longTerm = 1
			}
			args = append(args,
				author,
				fmt.Sprintf("压测搭子活动 #%d", i+1),
				tags,
				fmt.Sprintf("这是第 %d 条用于性能压测与 EXPLAIN 分析的搭子帖子。", i+1),
				campus+"体育馆",
				campus,
				4,
				fmt.Sprintf("wechat_bench_%d", author),
				"2小时",
				longTerm,
				eventStart,
				eventEnd,
				status,
				created,
				created,
			)
		}
		return b.String(), args
	}); err != nil {
		return fmt.Errorf("seed mate_posts: %w", err)
	}
	var postIDs []int64
	rows, err = db.QueryContext(ctx, "SELECT id FROM mate_posts ORDER BY id ASC LIMIT ?", numPosts)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		postIDs = append(postIDs, id)
	}
	rows.Close()
	fmt.Printf("seeded mate_posts: %d\n", len(postIDs))

	// 3. Applications (unique per mate_post_id, applicant_id)
	appStatuses := []string{"pending", "accepted", "rejected"}
	if err := batchInsert(ctx, db, 1000, numApps, func(from, to int) (string, []any) {
		var b strings.Builder
		b.WriteString("INSERT IGNORE INTO applications(mate_post_id, applicant_id, message, status, created_at) VALUES ")
		args := make([]any, 0, (to-from)*5)
		for i := from; i < to; i++ {
			if i > from {
				b.WriteByte(',')
			}
			b.WriteString("(?,?,?,?,?)")
			postIdx := i % len(postIDs)
			userOffset := 1 + (i / len(postIDs))
			applicant := userIDs[(postIdx+userOffset)%len(userIDs)]
			args = append(args, postIDs[postIdx], applicant, "想一起参加！", appStatuses[i%len(appStatuses)], baseTime.Add(time.Duration(i)*time.Minute))
		}
		return b.String(), args
	}); err != nil {
		return fmt.Errorf("seed applications: %w", err)
	}
	fmt.Printf("seeded applications target: %d\n", numApps)

	// 4. Mate favorites (unique per mate_post_id, user_id)
	if err := batchInsert(ctx, db, 1000, numFavs, func(from, to int) (string, []any) {
		var b strings.Builder
		b.WriteString("INSERT IGNORE INTO mate_favorites(mate_post_id, user_id, created_at) VALUES ")
		args := make([]any, 0, (to-from)*3)
		for i := from; i < to; i++ {
			if i > from {
				b.WriteByte(',')
			}
			b.WriteString("(?,?,?)")
			postIdx := i % len(postIDs)
			userOffset := 1 + (i / len(postIDs))
			uid := userIDs[(postIdx+userOffset)%len(userIDs)]
			args = append(args, postIDs[postIdx], uid, baseTime.Add(time.Duration(i)*time.Minute))
		}
		return b.String(), args
	}); err != nil {
		return fmt.Errorf("seed mate_favorites: %w", err)
	}
	fmt.Printf("seeded mate_favorites target: %d\n", numFavs)

	// 5. Conversations (up to 100 from accepted applications) + messages
	convRows, err := db.QueryContext(ctx, "SELECT a.id, p.author_id, a.applicant_id FROM applications a JOIN mate_posts p ON p.id=a.mate_post_id WHERE a.status='accepted' ORDER BY a.id ASC LIMIT 100")
	if err != nil {
		return err
	}
	type convPair struct {
		id     int64
		userA  int64
		userB  int64
		appID  int64
	}
	var pairs []convPair
	for convRows.Next() {
		var p convPair
		if err := convRows.Scan(&p.appID, &p.userA, &p.userB); err != nil {
			convRows.Close()
			return err
		}
		pairs = append(pairs, p)
	}
	convRows.Close()
	if len(pairs) > 0 {
		for i := range pairs {
			_, _ = db.ExecContext(ctx, "INSERT IGNORE INTO conversations(kind, application_id, user_a_id, user_b_id) VALUES ('direct',?,?,?)", pairs[i].appID, pairs[i].userA, pairs[i].userB)
			_ = db.QueryRowContext(ctx, "SELECT id FROM conversations WHERE application_id=?", pairs[i].appID).Scan(&pairs[i].id)
		}
		if err := batchInsert(ctx, db, 1000, numMsgs, func(from, to int) (string, []any) {
			var b strings.Builder
			b.WriteString("INSERT INTO messages(conversation_id, sender_id, content, msg_type, created_at, read_at) VALUES ")
			args := make([]any, 0, (to-from)*6)
			for i := from; i < to; i++ {
				if i > from {
					b.WriteByte(',')
				}
				b.WriteString("(?,?,?,'text',?,?)")
				pair := pairs[i%len(pairs)]
				sender := pair.userA
				if i%2 == 1 {
					sender = pair.userB
				}
				ts := baseTime.Add(time.Duration(i) * time.Second)
				var readAt any
				if i%3 != 0 {
					readAt = ts.Add(30 * time.Second)
				}
				args = append(args, pair.id, sender, fmt.Sprintf("压测私信消息 #%d", i+1), ts, readAt)
			}
			return b.String(), args
		}); err != nil {
			return fmt.Errorf("seed messages: %w", err)
		}
	}
	// Print authoritative table counts
	for _, tbl := range []string{"users", "mate_posts", "applications", "mate_favorites", "conversations", "messages"} {
		var cnt int64
		_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+tbl).Scan(&cnt)
		fmt.Printf("table %-16s = %d\n", tbl, cnt)
	}
	fmt.Printf("seed completed in %s\n", time.Since(start).Round(time.Millisecond))
	return nil
}

func batchInsert(ctx context.Context, db *sql.DB, batchSize, total int, build func(from, to int) (string, []any)) error {
	for i := 0; i < total; i += batchSize {
		end := min(i+batchSize, total)
		q, args := build(i, end)
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			return err
		}
	}
	return nil
}

func runExplain(dsn string, dropV10 bool) error {
	db, err := openDB(dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()

	mode := "WITH_V10_INDEXES"
	if dropV10 {
		mode = "WITHOUT_V10_INDEXES"
	}
	fmt.Printf("=== EXPLAIN (%s) ===\n", mode)

	queries := []struct {
		name string
		sql  string
	}{
		{
			name: "mate_square_campus_page1",
			sql:  "SELECT p.id, p.title, p.campus, p.created_at FROM mate_posts p JOIN users u ON u.id=p.author_id WHERE p.status='published' AND u.status='active' AND p.campus='仙林' ORDER BY p.created_at DESC, p.id DESC LIMIT 12 OFFSET 0",
		},
		{
			name: "mate_square_campus_event_range",
			sql:  "SELECT p.id, p.title, p.event_start_at FROM mate_posts p JOIN users u ON u.id=p.author_id WHERE p.status='published' AND u.status='active' AND p.campus='仙林' AND p.event_start_at >= UTC_TIMESTAMP(3) - INTERVAL 30 DAY ORDER BY p.created_at DESC, p.id DESC LIMIT 12",
		},
		{
			name: "author_published_posts",
			sql:  "SELECT p.id, p.title, p.created_at FROM mate_posts p WHERE p.author_id=5 AND p.status='published' ORDER BY p.created_at DESC, p.id DESC LIMIT 12",
		},
		{
			name: "unread_messages_count",
			sql:  "SELECT COUNT(*) FROM messages WHERE conversation_id=1 AND sender_id<>5 AND read_at IS NULL",
		},
	}

	for _, q := range queries {
		fmt.Printf("\n--- %s ---\n", q.name)
		var out string
		if err := db.QueryRowContext(ctx, "EXPLAIN ANALYZE "+q.sql).Scan(&out); err != nil {
			fmt.Printf("EXPLAIN ANALYZE error: %v\n", err)
			continue
		}
		fmt.Println(out)
	}
	return nil
}

func runHTTP(targetURL, cookie string, concurrency int, duration, warmup time.Duration) error {
	if strings.TrimSpace(targetURL) == "" {
		return fmt.Errorf("-url is required")
	}
	if concurrency < 1 {
		concurrency = 1
	}
	tr := &http.Transport{
		MaxIdleConns:        concurrency * 2,
		MaxIdleConnsPerHost: concurrency * 2,
		IdleConnTimeout:     60 * time.Second,
	}
	client := &http.Client{Transport: tr, Timeout: 15 * time.Second}

	doReq := func() (time.Duration, bool) {
		req, err := http.NewRequest(http.MethodGet, targetURL, nil)
		if err != nil {
			return 0, false
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		t0 := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return time.Since(t0), false
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return time.Since(t0), resp.StatusCode >= 200 && resp.StatusCode < 300
	}

	if warmup > 0 {
		deadline := time.Now().Add(warmup)
		for time.Now().Before(deadline) {
			doReq()
		}
	}

	var mu sync.Mutex
	var latencies []float64
	var okCount, errCount atomic.Int64

	start := time.Now()
	end := start.Add(duration)
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]float64, 0, 256)
			for time.Now().Before(end) {
				d, ok := doReq()
				if ok {
					okCount.Add(1)
					local = append(local, float64(d.Microseconds())/1000.0)
				} else {
					errCount.Add(1)
				}
			}
			mu.Lock()
			latencies = append(latencies, local...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	total := okCount.Load() + errCount.Load()
	qps := float64(total) / elapsed.Seconds()
	errRate := 0.0
	if total > 0 {
		errRate = float64(errCount.Load()) * 100 / float64(total)
	}
	sort.Float64s(latencies)
	fmt.Printf("URL=%s\n", targetURL)
	fmt.Printf("concurrency=%d duration=%.2fs total=%d ok=%d err=%d err_rate=%.2f%% QPS=%.1f\n",
		concurrency, elapsed.Seconds(), total, okCount.Load(), errCount.Load(), errRate, qps)
	fmt.Printf("latency_ms p50=%.2f p95=%.2f p99=%.2f max=%.2f\n",
		pct(latencies, 50), pct(latencies, 95), pct(latencies, 99), pct(latencies, 100))
	return nil
}

func runWSScale(url1, url2, token1, token2 string, convID int64, count int) error {
	if url1 == "" || url2 == "" || token1 == "" || token2 == "" || convID < 1 {
		return fmt.Errorf("ws-scale requires -url1 -url2 -token1 -token2 -conv-id")
	}
	wsURL := func(base string) (string, error) {
		u, err := url.Parse(base)
		if err != nil {
			return "", err
		}
		if u.Scheme == "https" {
			u.Scheme = "wss"
		} else {
			u.Scheme = "ws"
		}
		u.Path = "/ws"
		return u.String(), nil
	}
	ws1, err := wsURL(url1)
	if err != nil {
		return err
	}
	ws2, err := wsURL(url2)
	if err != nil {
		return err
	}
	dial := func(target, token string) (*websocket.Conn, error) {
		h := http.Header{}
		h.Set("Cookie", "campus_token="+token)
		c, _, err := websocket.DefaultDialer.Dial(target, h)
		return c, err
	}
	c1, err := dial(ws1, token1)
	if err != nil {
		return fmt.Errorf("dial instance1: %w", err)
	}
	defer c1.Close()
	c2, err := dial(ws2, token2)
	if err != nil {
		return fmt.Errorf("dial instance2: %w", err)
	}
	defer c2.Close()

	send := func(base, token, text string) error {
		body, _ := json.Marshal(map[string]string{"content": text})
		req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/messages/%d/messages", strings.TrimRight(base, "/"), convID), bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", "campus_token="+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			b, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("send status=%d body=%s", resp.StatusCode, string(b))
		}
		return nil
	}

	waitFor := func(conn *websocket.Conn, marker string) (time.Duration, error) {
		t0 := time.Now()
		deadline := t0.Add(5 * time.Second)
		for time.Now().Before(deadline) {
			_ = conn.SetReadDeadline(deadline)
			_, payload, err := conn.ReadMessage()
			if err != nil {
				return 0, err
			}
			if strings.Contains(string(payload), marker) {
				return time.Since(t0), nil
			}
		}
		return 0, fmt.Errorf("timeout waiting for %s", marker)
	}

	var lats []float64
	delivered := 0
	total := count * 2
	for i := 0; i < count; i++ {
		m1 := fmt.Sprintf("cross-1to2-%d-%d", i, time.Now().UnixNano())
		if err := send(url1, token1, m1); err != nil {
			return err
		}
		if d, err := waitFor(c2, m1); err == nil {
			delivered++
			lats = append(lats, float64(d.Microseconds())/1000.0)
		}
		m2 := fmt.Sprintf("cross-2to1-%d-%d", i, time.Now().UnixNano())
		if err := send(url2, token2, m2); err != nil {
			return err
		}
		if d, err := waitFor(c1, m2); err == nil {
			delivered++
			lats = append(lats, float64(d.Microseconds())/1000.0)
		}
	}
	sort.Float64s(lats)
	fmt.Printf("ws-scale delivered=%d/%d (%.1f%%) latency_ms p50=%.2f p95=%.2f max=%.2f\n",
		delivered, total, float64(delivered)*100/float64(total), pct(lats, 50), pct(lats, 95), pct(lats, 100))
	if delivered != total {
		return fmt.Errorf("incomplete cross-node delivery: %d/%d", delivered, total)
	}
	return nil
}

func runWSConn(targetURL, cookie string, targetConns int, hold time.Duration) error {
	if targetURL == "" {
		return fmt.Errorf("-url is required")
	}
	var mBefore, mAfter runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&mBefore)

	start := time.Now()
	conns := make([]*websocket.Conn, 0, targetConns)
	var mu sync.Mutex
	var okCount, failCount atomic.Int64
	sem := make(chan struct{}, 64)
	var wg sync.WaitGroup
	for i := 0; i < targetConns; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			h := http.Header{}
			if cookie != "" {
				h.Set("Cookie", cookie)
			}
			dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
			c, _, err := dialer.Dial(targetURL, h)
			if err != nil {
				failCount.Add(1)
				return
			}
			okCount.Add(1)
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
		}()
	}
	wg.Wait()
	dialElapsed := time.Since(start)
	time.Sleep(hold)

	runtime.GC()
	runtime.ReadMemStats(&mAfter)
	for _, c := range conns {
		_ = c.Close()
	}
	deltaMB := float64(int64(mAfter.HeapAlloc)-int64(mBefore.HeapAlloc)) / (1024 * 1024)
	fmt.Printf("ws-conn target=%d connected=%d failed=%d dial_time=%.2fs hold=%s client_heap_delta_mb=%.2f\n",
		targetConns, okCount.Load(), failCount.Load(), dialElapsed.Seconds(), hold, deltaMB)
	return nil
}

func pct(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	idx := int(math.Ceil(p/100.0*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
