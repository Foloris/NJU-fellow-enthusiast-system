package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const authCacheTTL = 2 * time.Minute

func authCacheKey(id int64) string { return "auth:user:" + strconv.FormatInt(id, 10) }

// authCacheEntry stores the user snapshot together with the session version,
// because model.User intentionally hides TokenVersion from JSON responses.
type authCacheEntry struct {
	User         model.User `json:"user"`
	TokenVersion int        `json:"tokenVersion"`
}

func (s *Service) cachedAuthUser(ctx context.Context, id int64, tokenVersion int) (*model.User, bool) {
	if s.store == nil {
		return nil, false
	}
	raw, ok, err := s.store.Get(ctx, authCacheKey(id))
	if err != nil {
		slog.Warn("auth cache read failed; falling back to MySQL", "user", id, "error", err)
		return nil, false
	}
	if !ok {
		return nil, false
	}
	var entry authCacheEntry
	if err := json.Unmarshal([]byte(raw), &entry); err != nil || entry.User.ID != id {
		return nil, false
	}
	u := entry.User
	u.TokenVersion = entry.TokenVersion
	if u.Status != "active" {
		return nil, true
	}
	if tokenVersion != 0 && u.TokenVersion != tokenVersion {
		return nil, true
	}
	return &u, true
}

func (s *Service) cacheAuthUser(ctx context.Context, u model.User) {
	if s.store == nil || u.ID < 1 || u.Status != "active" {
		return
	}
	payload, err := json.Marshal(authCacheEntry{User: u, TokenVersion: u.TokenVersion})
	if err != nil {
		return
	}
	if err := s.store.Set(ctx, authCacheKey(u.ID), string(payload), authCacheTTL); err != nil {
		slog.Warn("auth cache write failed", "user", u.ID, "error", err)
	}
}

// invalidateAuthCache drops the cached session snapshot so password changes,
// resets and bans take effect immediately on every device.
func (s *Service) invalidateAuthCache(ctx context.Context, userID int64) {
	if s.store == nil || userID < 1 {
		return
	}
	if err := s.store.Del(ctx, authCacheKey(userID)); err != nil {
		slog.Warn("auth cache delete failed", "user", userID, "error", err)
	}
}

type claims struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Role         string `json:"role"`
	TokenVersion int    `json:"tv,omitempty"`
	jwt.RegisteredClaims
}

type Tokens struct{ secret []byte }

func NewTokens(secret string) *Tokens { return &Tokens{secret: []byte(secret)} }
func (t *Tokens) Sign(user model.User) (string, error) {
	now := time.Now()
	tv := user.TokenVersion
	if tv < 1 {
		tv = 1
	}
	c := claims{ID: user.ID, Username: user.Username, Role: user.Role, TokenVersion: tv, RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(user.ID, 10), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour))}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
}
func (t *Tokens) Verify(raw string) (int64, error) {
	id, _, err := t.VerifySession(raw)
	return id, err
}
func (t *Tokens) VerifySession(raw string) (int64, int, error) {
	c := &claims{}
	token, err := jwt.ParseWithClaims(raw, c, func(_ *jwt.Token) (any, error) { return t.secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return 0, 0, err
	}
	if !token.Valid || c.ID < 1 {
		return 0, 0, errors.New("invalid token")
	}
	return c.ID, c.TokenVersion, nil
}

func (s *Service) Authenticate(ctx context.Context, raw string) (*model.User, error) {
	if raw == "" {
		return nil, nil
	}
	id, tv, err := s.Tokens.VerifySession(raw)
	if err != nil {
		return nil, nil
	}
	if cached, hit := s.cachedAuthUser(ctx, id, tv); hit {
		if cached == nil {
			return nil, nil
		}
		cached.Status = ""
		return cached, nil
	}
	u, err := s.authSource().UserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if u.Status != "active" {
		return nil, nil
	}
	s.cacheAuthUser(ctx, u)
	if tv != 0 && u.TokenVersion != tv {
		return nil, nil
	}
	u.Status = ""
	return &u, nil
}

type RegisterInput struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	EmailCode string `json:"emailCode"`
}
type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type ProfileInput struct {
	Nickname string  `json:"nickname"`
	Bio      string  `json:"bio"`
	Avatar   *string `json:"avatar"`
}
type ChangePasswordInput struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (s *Service) ChangePassword(ctx context.Context, user model.User, in ChangePasswordInput) (model.User, error) {
	if in.CurrentPassword == "" {
		return model.User{}, fail(400, "请输入当前密码")
	}
	if !length(in.NewPassword, 8, 72) || len(in.NewPassword) > 72 {
		return model.User{}, fail(400, "新密码至少8个字符，且不超过72字节")
	}
	if in.CurrentPassword == in.NewPassword {
		return model.User{}, fail(400, "新密码不能与当前密码相同")
	}
	current, err := s.authSource().UserByID(ctx, user.ID)
	if err != nil {
		return model.User{}, missing(err, "用户不存在")
	}
	if bcrypt.CompareHashAndPassword([]byte(current.PasswordHash), []byte(in.CurrentPassword)) != nil {
		return model.User{}, fail(401, "当前密码不正确")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), 12)
	if err != nil {
		return model.User{}, err
	}
	updated, err := s.authSource().UpdatePassword(ctx, user.ID, string(hash))
	if err != nil {
		return model.User{}, err
	}
	s.invalidateAuthCache(ctx, user.ID)
	updated.Status = ""
	return updated, nil
}

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_\x{4e00}-\x{9fa5}]+$`)

func (s *Service) Register(ctx context.Context, in RegisterInput) (model.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	in.Nickname = strings.TrimSpace(in.Nickname)
	if !length(in.Username, 3, 24) || !usernamePattern.MatchString(in.Username) {
		return model.User{}, fail(400, "账号须为3—24个字符，仅包含中英文、数字或下划线")
	}
	if !length(in.Password, 8, 72) || len(in.Password) > 72 {
		return model.User{}, fail(400, "密码至少8个字符，且不超过72字节")
	}
	if !length(in.Nickname, 1, 30) {
		return model.User{}, fail(400, "昵称应为1—30个字符")
	}
	email, err := s.campusEmail(in.Email)
	if err != nil {
		return model.User{}, err
	}
	if !verificationCodePattern.MatchString(in.EmailCode) {
		return model.User{}, fail(400, "请输入邮箱收到的6位验证码")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), 12)
	if err != nil {
		return model.User{}, err
	}
	u, err := s.Repo.RegisterVerified(ctx, in.Username, string(hash), in.Nickname, email, s.codeHash(email, in.EmailCode))
	if repository.Duplicate(err) {
		return u, fail(409, "账号或邮箱已经被使用")
	}
	if errors.Is(err, repository.ErrCodeInvalid) {
		return u, fail(400, "验证码错误、已过期或已使用，请检查后重新发送")
	}
	if errors.Is(err, repository.ErrCodeAttempts) {
		return u, fail(429, "验证码错误次数过多，请重新发送验证码")
	}
	u.Status = ""
	return u, err
}

func (s *Service) Login(ctx context.Context, in LoginInput) (model.User, error) {
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.Password == "" {
		return model.User{}, fail(400, "请输入账号和密码")
	}
	u, err := s.Repo.UserByUsername(ctx, in.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, fail(401, "账号或密码不正确")
	}
	if err != nil {
		return u, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		return model.User{}, fail(401, "账号或密码不正确")
	}
	if u.Status == "banned" {
		return model.User{}, fail(403, "该账号已被封禁，请联系管理员申诉")
	}
	u.Status = ""
	return u, nil
}

func (s *Service) UpdateProfile(ctx context.Context, user model.User, in ProfileInput) (model.User, error) {
	in.Nickname = strings.TrimSpace(in.Nickname)
	in.Bio = strings.TrimSpace(in.Bio)
	trimPointer(&in.Avatar)
	if !length(in.Nickname, 1, 30) || !length(in.Bio, 0, 200) || !optionalLength(in.Avatar, 500) {
		return model.User{}, fail(400, "个人资料长度不符合要求")
	}
	if in.Avatar == nil {
		in.Avatar = user.Avatar
	}
	u, err := s.Repo.UpdateProfile(ctx, user.ID, in.Nickname, in.Bio, in.Avatar)
	if err == nil {
		s.invalidateAuthCache(ctx, user.ID)
	}
	u.Status = ""
	return u, err
}

type PublicUser struct {
	ID            int64   `json:"id"`
	Username      string  `json:"username"`
	Nickname      string  `json:"nickname"`
	Avatar        *string `json:"avatar"`
	Bio           string  `json:"bio"`
	Role          string  `json:"role"`
	CreatedAt     string  `json:"createdAt"`
	ExchangeCount int     `json:"exchangeCount"`
	MateCount     int     `json:"mateCount"`
}

func (s *Service) PublicUser(ctx context.Context, id int64) (PublicUser, error) {
	u, err := s.Repo.UserByID(ctx, id)
	if err != nil {
		return PublicUser{}, missing(err, "用户不存在")
	}
	if u.Status != "active" {
		return PublicUser{}, fail(404, "用户不存在")
	}
	exchanges, mates, err := s.Repo.UserCounts(ctx, id)
	return PublicUser{ID: u.ID, Username: u.Username, Nickname: u.Nickname, Avatar: u.Avatar, Bio: u.Bio, Role: u.Role, CreatedAt: u.CreatedAt, ExchangeCount: exchanges, MateCount: mates}, err
}
