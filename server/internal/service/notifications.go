package service

import (
	"context"
	"log/slog"

	"campus-fellow/server/internal/model"
)

func (s *Service) notifyUser(ctx context.Context, userID int64, category, kind, title, body, link string, actorID *int64) {
	if s.Repo == nil || userID <= 0 {
		return
	}
	if actorID != nil && *actorID == userID {
		return
	}
	if actorID != nil {
		if ok, err := s.Repo.CanSee(ctx, userID, *actorID, false); err != nil || !ok {
			return
		}
	}
	item, created, err := s.Repo.CreateNotification(ctx, userID, category, kind, title, body, link, actorID)
	if err != nil {
		slog.Error("create notification failed", "userId", userID, "kind", kind, "error", err)
		return
	}
	if !created {
		return
	}
	if s.Events != nil {
		s.Events.Publish([]int64{userID}, Event{Type: "notification:new", Notification: &item})
	}
}

func (s *Service) Notifications(ctx context.Context, user model.User, category string, page, pageSize int) (model.Page[model.Notification], error) {
	if !contains(category, "", "all", "system", "interaction", "recruitment") {
		category = "all"
	}
	return s.Repo.ListNotifications(ctx, user.ID, category, page, pageSize)
}

func (s *Service) MarkNotificationRead(ctx context.Context, user model.User, id int64) error {
	ok, err := s.Repo.MarkNotificationRead(ctx, user.ID, id)
	if err != nil {
		return err
	}
	if !ok {
		return fail(404, "通知不存在")
	}
	return nil
}

func (s *Service) MarkAllNotificationsRead(ctx context.Context, user model.User) error {
	return s.Repo.MarkAllNotificationsRead(ctx, user.ID)
}

func (s *Service) MyFavorites(ctx context.Context, user model.User) (model.FavoritesPayload, error) {
	posts, err := s.Repo.FavoriteExchanges(ctx, user.ID)
	if err != nil {
		return model.FavoritesPayload{}, err
	}
	mates, err := s.Repo.FavoriteMates(ctx, user.ID)
	if err != nil {
		return model.FavoritesPayload{}, err
	}
	for i := range mates {
		protectContact(&mates[i], user)
	}
	return model.FavoritesPayload{Posts: posts, Mates: mates}, nil
}
