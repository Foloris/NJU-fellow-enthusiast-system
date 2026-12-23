package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"campus-fellow/server/internal/cache"
	"campus-fellow/server/internal/config"
	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/realtime"
	"campus-fellow/server/internal/service"
)

const (
	defaultAuthRateLimit = 20
	authRateWindow       = time.Minute
)

type API struct {
	service        *service.Service
	hub            *realtime.Hub
	cfg            config.Config
	mux            *http.ServeMux
	limiter        cache.RateLimiter
	loginLimit     int
	registerLimit  int
	emailCodeLimit int
}
// Option configures optional HTTP-layer dependencies such as the rate limiter.
type Option func(*API)

func WithRateLimiter(limiter cache.RateLimiter) Option {
	return func(a *API) {
		if limiter != nil {
			a.limiter = limiter
		}
	}
}

// WithAuthRateLimits overrides the per-minute limits for login, register and
// email-code endpoints. Non-positive values keep the default.
func WithAuthRateLimits(login, register, emailCode int) Option {
	return func(a *API) {
		if login > 0 {
			a.loginLimit = login
		}
		if register > 0 {
			a.registerLimit = register
		}
		if emailCode > 0 {
			a.emailCodeLimit = emailCode
		}
	}
}
type endpoint func(http.ResponseWriter, *http.Request, model.User) error
type messageResponse struct {
	Message string `json:"message"`
}
type idResponse struct {
	ID      int64  `json:"id"`
	Message string `json:"message,omitempty"`
}
type userResponse struct {
	User *model.User `json:"user"`
}

func New(s *service.Service, hub *realtime.Hub, cfg config.Config, options ...Option) http.Handler {
	a := &API{
		service: s, hub: hub, cfg: cfg, mux: http.NewServeMux(),
		limiter: cache.NewMemoryLimiter(), loginLimit: defaultAuthRateLimit,
		registerLimit: defaultAuthRateLimit, emailCodeLimit: defaultAuthRateLimit,
	}
	for _, option := range options {
		if option != nil {
			option(a)
		}
	}
	a.routes()
	a.socialRoutes()
	uploads := http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadDir)))
	a.mux.Handle("GET /uploads/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=604800")
		uploads.ServeHTTP(w, r)
	}))
	a.mux.HandleFunc("/", a.frontend)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("request panic", "path", r.URL.Path, "panic", recovered)
				writeJSON(w, 500, messageResponse{Message: "服务器发生错误"})
			}
		}()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			r.URL.Path = strings.TrimRight(r.URL.Path, "/")
		}
		a.mux.ServeHTTP(w, r)
	})
}

// throttle applies the sliding-window limiter per client IP + route scope.
// A limiter failure (e.g. Redis outage) fails open so auth keeps working.
func (a *API) throttle(r *http.Request, scope string, limit int) error {
	if a.limiter == nil || limit <= 0 {
		return nil
	}
	allowed, retryAfter, err := a.limiter.Allow(r.Context(), "ratelimit:"+scope+":"+a.clientIP(r), limit, authRateWindow)
	if err != nil {
		slog.Warn("rate limiter failed; allowing request", "scope", scope, "error", err)
		return nil
	}
	if allowed {
		return nil
	}
	if retryAfter < 1 {
		retryAfter = 1
	}
	return &service.Error{Status: http.StatusTooManyRequests, Message: "请求过于频繁，请稍后再试", RetryAfter: retryAfter}
}

func (a *API) clientIP(r *http.Request) string {
	if a.cfg.TrustProxy {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			first, _, _ := strings.Cut(forwarded, ",")
			if ip := strings.TrimSpace(first); ip != "" {
				return ip
			}
		}
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func (a *API) handle(pattern, role string, fn endpoint) {
	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		raw := ""
		if cookie, err := r.Cookie("campus_token"); err == nil {
			raw = cookie.Value
		}
		if raw == "" && strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			raw = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
		u, err := a.service.Authenticate(r.Context(), raw)
		if err != nil {
			writeError(w, r, err)
			return
		}
		user := model.User{}
		if u != nil {
			user = *u
		}
		if role != "" && u == nil {
			writeError(w, r, &service.Error{Status: 401, Message: "请先登录后再继续"})
			return
		}
		if role == "admin" && user.Role != "admin" {
			writeError(w, r, &service.Error{Status: 403, Message: "仅管理员可以访问"})
			return
		}
		if err := fn(w, r, user); err != nil {
			writeError(w, r, err)
		}
	})
}

func writeJSON[T any](w http.ResponseWriter, status int, value T) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("encode response", "error", err)
	}
}
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var e *service.Error
	if errors.As(err, &e) {
		if e.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(e.RetryAfter))
		}
		writeJSON(w, e.Status, messageResponse{Message: e.Message})
		return
	}
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSON(w, 500, messageResponse{Message: "服务器发生错误，请稍后重试"})
}
func decode[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var value T
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&value); err != nil {
		return value, &service.Error{Status: 400, Message: "请求内容格式不正确或超过1MB"}
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return value, &service.Error{Status: 400, Message: "请求只能包含一个JSON对象"}
	}
	return value, nil
}
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, &service.Error{Status: 400, Message: "无效的记录编号"}
	}
	return id, nil
}
func number(value string, fallback, maximum int) int {
	v, err := strconv.Atoi(value)
	if err != nil || v < 1 {
		return fallback
	}
	return min(v, maximum)
}
func filter(r *http.Request) model.Filter {
	q := r.URL.Query()
	return model.Filter{
		Query:       strings.TrimSpace(q.Get("q")),
		Media:       q.Get("media"),
		Recommended: q.Get("recommended") == "true",
		Tags:        q["tag"],
		Campus:      strings.TrimSpace(q.Get("campus")),
		OpenOnly:    q.Get("openOnly") == "true",
		TimeRange:   strings.TrimSpace(q.Get("timeRange")),
		EventRange:  strings.TrimSpace(q.Get("eventRange")),
		EventDate:   strings.TrimSpace(q.Get("eventDate")),
		Mine:        q.Get("mine") == "true",
		Page:        number(q.Get("page"), 1, 1000000),
		PageSize:    number(q.Get("pageSize"), 12, 50),
	}
}
func (a *API) cookie(w http.ResponseWriter, value string, clear bool) {
	cookie := &http.Cookie{Name: "campus_token", Value: value, Path: "/", HttpOnly: true, Secure: a.cfg.Production, SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 60 * 60}
	if clear {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(1, 0)
	}
	http.SetCookie(w, cookie)
}
func (a *API) session(w http.ResponseWriter, user model.User, status int) error {
	token, err := a.service.Tokens.Sign(user)
	if err != nil {
		return err
	}
	a.cookie(w, token, false)
	writeJSON(w, status, userResponse{User: &user})
	return nil
}
func (a *API) frontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/uploads/") || r.URL.Path == "/ws" {
		writeJSON(w, 404, messageResponse{Message: "接口不存在"})
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		writeJSON(w, 405, messageResponse{Message: "不支持的请求方法"})
		return
	}
	clean := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	file := filepath.Join(a.cfg.ClientDir, filepath.FromSlash(clean))
	info, err := os.Stat(file)
	if err == nil && !info.IsDir() {
		if clean == "index.html" {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		}
		http.ServeFile(w, r, file)
		return
	}
	index := filepath.Join(a.cfg.ClientDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		writeJSON(w, 503, messageResponse{Message: "前端尚未构建，请运行 npm run build 或使用 Vite 开发服务"})
		return
	}
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	http.ServeFile(w, r, index)
}
