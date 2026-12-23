package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"campus-fellow/server/internal/cache"
	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/repository"
)

type Error struct {
	Status     int
	Message    string
	RetryAfter int
}

func (e *Error) Error() string              { return e.Message }
func fail(status int, message string) error { return &Error{Status: status, Message: message} }
func missing(err error, message string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fail(http.StatusNotFound, message)
	}
	return err
}

type Service struct {
	Repo        *repository.Repository
	Tokens      *Tokens
	Events      Publisher
	emailDomain string
	mailer      VerificationMailer
	store       cache.Store
	mateLister  mateLister
	authUsers   authUserRepository
}

// mateLister is the subset of repository methods needed by the cached mate
// listing. Keeping it as an interface lets unit tests exercise the Cache-Aside
// flow without MySQL.
type mateLister interface {
	Mates(ctx context.Context, viewer int64, f model.Filter) (model.Page[model.Mate], error)
}

// authUserRepository is the subset of repository methods used by session
// authentication and password changes.
type authUserRepository interface {
	UserByID(ctx context.Context, id int64) (model.User, error)
	UpdatePassword(ctx context.Context, id int64, passwordHash string) (model.User, error)
}

type VerificationMailer interface {
	SendVerification(context.Context, string, string) error
}
type Option func(*Service)

func WithEmailVerification(domain string, mailer VerificationMailer) Option {
	return func(s *Service) { s.emailDomain = domain; s.mailer = mailer }
}

// WithCache injects an optional cache store (Redis in production). Passing nil
// or NoopStore disables caching and keeps direct MySQL behaviour.
func WithCache(store cache.Store) Option {
	return func(s *Service) { s.store = store }
}

func New(repo *repository.Repository, tokens *Tokens, events Publisher, options ...Option) *Service {
	s := &Service{Repo: repo, Tokens: tokens, Events: events, emailDomain: "smail.nju.edu.cn", mateLister: repo, authUsers: repo}
	for _, option := range options {
		option(s)
	}
	return s
}

func (s *Service) matesSource() mateLister {
	if s.mateLister != nil {
		return s.mateLister
	}
	return s.Repo
}

func (s *Service) authSource() authUserRepository {
	if s.authUsers != nil {
		return s.authUsers
	}
	return s.Repo
}
