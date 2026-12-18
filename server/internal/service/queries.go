package service

import (
	"campus-fellow/server/internal/model"
	"context"
)

func (s *Service) Health(ctx context.Context) error {
	if err := s.Repo.Ping(ctx); err != nil {
		return fail(503, "数据库暂不可用")
	}
	return nil
}
func (s *Service) MyApplications(ctx context.Context, user model.User, received bool) ([]model.MyApplication, error) {
	return s.Repo.MyApplications(ctx, user.ID, received)
}
func (s *Service) Conversations(ctx context.Context, user model.User) ([]model.Conversation, error) {
	return s.Repo.Conversations(ctx, user.ID)
}
func (s *Service) Summary(ctx context.Context) (model.Summary, error) { return s.Repo.Summary(ctx) }
func (s *Service) AdminUsers(ctx context.Context, q string) ([]model.AdminUser, error) {
	return s.Repo.AdminUsers(ctx, q)
}
func (s *Service) AdminContent(ctx context.Context, kind, q string) ([]model.AdminContent, error) {
	return s.Repo.AdminContent(ctx, kind, q)
}
func (s *Service) Reports(ctx context.Context, status string) ([]model.Report, error) {
	if !contains(status, "pending", "resolved", "dismissed") {
		status = "pending"
	}
	return s.Repo.Reports(ctx, status)
}

func (s *Service) NotificationSummary(ctx context.Context, user model.User) (model.NotificationSummary, error) {
	return s.Repo.NotificationSummary(ctx, user.ID)
}

func (s *Service) PublicProfile(ctx context.Context, viewer model.User, targetID int64) (model.PublicProfile, error) {
	target, err := s.Repo.UserByID(ctx, targetID)
	if err != nil {
		return model.PublicProfile{}, missing(err, "用户不存在")
	}
	visible, err := s.Repo.CanSee(ctx, viewer.ID, targetID, false)
	if err != nil {
		return model.PublicProfile{}, err
	}
	if !visible || target.Status == "banned" {
		return model.PublicProfile{}, fail(404, "该用户主页暂不可见")
	}
	exchanges, mates, err := s.Repo.UserCounts(ctx, targetID)
	if err != nil {
		return model.PublicProfile{}, err
	}
	postsPage, err := s.Repo.Exchanges(ctx, viewer.ID, model.Filter{AuthorID: targetID, Page: 1, PageSize: 24})
	if err != nil {
		return model.PublicProfile{}, err
	}
	matesPage, err := s.Repo.Mates(ctx, viewer.ID, model.Filter{AuthorID: targetID, Page: 1, PageSize: 24})
	if err != nil {
		return model.PublicProfile{}, err
	}
	for i := range matesPage.Items {
		protectContact(&matesPage.Items[i], viewer)
	}
	return model.PublicProfile{
		User: model.Author{
			ID:       target.ID,
			Username: target.Username,
			Nickname: target.Nickname,
			Avatar:   target.Avatar,
		},
		Bio:           target.Bio,
		CreatedAt:     target.CreatedAt,
		ExchangeCount: exchanges,
		MateCount:     mates,
		Posts:         postsPage.Items,
		Mates:         matesPage.Items,
	}, nil
}
