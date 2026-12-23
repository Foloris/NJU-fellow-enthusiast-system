package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"campus-fellow/server/internal/cache"
	"campus-fellow/server/internal/config"
	"campus-fellow/server/internal/realtime"
	"campus-fellow/server/internal/service"
)

func TestAuthEndpointsRateLimitReturns429(t *testing.T) {
	hub := realtime.New()
	defer hub.Close()
	svc := service.New(nil, service.NewTokens("unit-test-secret-with-at-least-32-bytes"), hub)
	handler := New(svc, hub, config.Config{},
		WithRateLimiter(cache.NewMemoryLimiter()),
		WithAuthRateLimits(2, 2, 2),
	)

	// Each protected endpoint has its own IP + route bucket.
	for _, tc := range []struct {
		name string
		path string
		body string
	}{
		{"login", "/api/auth/login", "{"},
		{"register", "/api/auth/register", "{"},
		{"email-code", "/api/auth/email-code", "{"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				w := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.RemoteAddr = "203.0.113.9:51000"
				handler.ServeHTTP(w, req)
				if w.Code == http.StatusTooManyRequests {
					t.Fatalf("request %d was rate limited too early (body=%s)", i+1, w.Body.String())
				}
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.RemoteAddr = "203.0.113.9:51000"
			handler.ServeHTTP(w, req)
			if w.Code != http.StatusTooManyRequests {
				t.Fatalf("status=%d body=%s, want 429", w.Code, w.Body.String())
			}
			retry, err := strconv.Atoi(w.Header().Get("Retry-After"))
			if err != nil || retry < 1 {
				t.Fatalf("Retry-After=%q, want positive integer", w.Header().Get("Retry-After"))
			}
			var body struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not JSON: %v body=%s", err, w.Body.String())
			}
			if body.Message != "请求过于频繁，请稍后再试" {
				t.Fatalf("unexpected message: %q", body.Message)
			}
		})
	}

	// A different client IP still gets its own quota.
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader("{"))
	req.RemoteAddr = "203.0.113.10:51000"
	handler.ServeHTTP(w, req)
	if w.Code == http.StatusTooManyRequests {
		t.Fatal("another client IP should not share the rate limit bucket")
	}
}

func TestClientIPRespectsTrustProxy(t *testing.T) {
	t.Run("untrusted ignores forwarded header", func(t *testing.T) {
		hub := realtime.New()
		defer hub.Close()
		svc := service.New(nil, service.NewTokens("unit-test-secret-with-at-least-32-bytes"), hub)
		handler := New(svc, hub, config.Config{TrustProxy: false},
			WithRateLimiter(cache.NewMemoryLimiter()),
			WithAuthRateLimits(1, 1, 1),
		)
		for i, xff := range []string{"198.51.100.1", "198.51.100.2"} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader("{"))
			req.RemoteAddr = "203.0.113.20:51000"
			req.Header.Set("X-Forwarded-For", xff)
			handler.ServeHTTP(w, req)
			if i == 0 && w.Code == http.StatusTooManyRequests {
				t.Fatalf("first request should pass, got 429")
			}
			if i == 1 && w.Code != http.StatusTooManyRequests {
				t.Fatalf("second request with spoofed X-Forwarded-For should share RemoteAddr bucket and return 429, got %d", w.Code)
			}
		}
	})

	t.Run("trusted uses forwarded header", func(t *testing.T) {
		hub := realtime.New()
		defer hub.Close()
		svc := service.New(nil, service.NewTokens("unit-test-secret-with-at-least-32-bytes"), hub)
		handler := New(svc, hub, config.Config{TrustProxy: true},
			WithRateLimiter(cache.NewMemoryLimiter()),
			WithAuthRateLimits(1, 1, 1),
		)
		for _, xff := range []string{"198.51.100.1", "198.51.100.2"} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader("{"))
			req.RemoteAddr = "10.0.0.1:51000"
			req.Header.Set("X-Forwarded-For", xff)
			handler.ServeHTTP(w, req)
			if w.Code == http.StatusTooManyRequests {
				t.Fatalf("distinct X-Forwarded-For %s should have distinct bucket when TrustProxy=true", xff)
			}
		}
	})
}
