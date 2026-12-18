package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"campus-fellow/server/internal/model"
)

func previewText(s string, maxRunes int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes]) + "…"
}

func canManage(user model.User, owner int64) bool {
	return user.Role == "admin" || user.ID != 0 && user.ID == owner
}
func (s *Service) Exchanges(ctx context.Context, user model.User, f model.Filter) (model.Page[model.Exchange], error) {
	if err := validateTags(&f.Tags, false); err != nil {
		return model.Page[model.Exchange]{}, err
	}
	if f.Mine && user.ID == 0 {
		return model.Page[model.Exchange]{}, fail(401, "请先登录")
	}
	return s.Repo.Exchanges(ctx, user.ID, f)
}

type ExchangeDetail struct {
	Post     model.Exchange  `json:"post"`
	Comments []model.Comment `json:"comments"`
}

func (s *Service) Exchange(ctx context.Context, user model.User, id int64) (ExchangeDetail, error) {
	p, err := s.Repo.Exchange(ctx, id, user.ID)
	if err != nil {
		return ExchangeDetail{}, missing(err, "帖子不存在")
	}
	if p.Status != "published" && !canManage(user, p.AuthorID) {
		return ExchangeDetail{}, fail(404, "帖子不存在或已被下架")
	}
	comments, err := s.Repo.Comments(ctx, id, user.ID)
	return ExchangeDetail{Post: p, Comments: comments}, err
}
func (s *Service) CreateExchange(ctx context.Context, user model.User, in model.ExchangeInput) (int64, error) {
	if err := validateExchange(&in); err != nil {
		return 0, err
	}
	return s.Repo.CreateExchange(ctx, user.ID, in)
}
func (s *Service) UpdateExchange(ctx context.Context, user model.User, id int64, in model.ExchangeInput) error {
	p, err := s.Repo.Exchange(ctx, id, user.ID)
	if err != nil {
		return missing(err, "帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能修改自己发布的帖子")
	}
	if err := validateExchange(&in); err != nil {
		return err
	}
	return s.Repo.UpdateExchange(ctx, id, in)
}
func (s *Service) DeleteExchange(ctx context.Context, user model.User, id int64) error {
	p, err := s.Repo.Exchange(ctx, id, user.ID)
	if err != nil {
		return missing(err, "帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能删除自己发布的帖子")
	}
	return s.Repo.DeleteExchange(ctx, id)
}

type Reaction struct {
	Active bool `json:"active"`
	Count  int  `json:"count"`
}

func (s *Service) React(ctx context.Context, user model.User, id int64, favorite bool) (Reaction, error) {
	active, count, err := s.Repo.ToggleReaction(ctx, id, user.ID, favorite)
	if err != nil {
		return Reaction{Active: active, Count: count}, missing(err, "帖子不存在或已被下架")
	}
	if active && !favorite {
		if p, err := s.Repo.Exchange(ctx, id, user.ID); err == nil && p.AuthorID != user.ID {
			s.notifyUser(ctx, p.AuthorID, "interaction", "post_liked", "收到新的点赞",
				fmt.Sprintf("%s 赞了你的分享「%s」", user.Nickname, previewText(p.Title, 24)),
				fmt.Sprintf("/exchange/%d", id), &user.ID)
		}
	}
	return Reaction{Active: active, Count: count}, nil
}
func (s *Service) CreateComment(ctx context.Context, user model.User, id int64, content string, parent *int64) (model.Comment, error) {
	content = strings.TrimSpace(content)
	if !length(content, 1, 500) {
		return model.Comment{}, fail(400, "评论内容应为1—500个字符")
	}
	p, err := s.Repo.Exchange(ctx, id, user.ID)
	if err != nil {
		return model.Comment{}, missing(err, "帖子不存在或已被下架")
	}
	if p.Status != "published" {
		return model.Comment{}, fail(404, "帖子不存在或已被下架")
	}
	commentID, recipient, err := s.Repo.CreateComment(ctx, id, user.ID, content, parent)
	if err != nil {
		return model.Comment{}, missing(err, "回复的评论不存在")
	}
	if parent != nil {
		s.notifyUser(ctx, recipient, "interaction", "comment_replied", "评论有新回复", fmt.Sprintf("%s 回复了你：%s", user.Nickname, previewText(content, 50)), fmt.Sprintf("/exchange/%d#comment-%d", id, commentID), &user.ID)
	} else if p.AuthorID != user.ID {
		s.notifyUser(ctx, p.AuthorID, "interaction", "post_commented", "帖子有新评论",
			fmt.Sprintf("%s 评论了「%s」：%s", user.Nickname, previewText(p.Title, 20), previewText(content, 40)),
			fmt.Sprintf("/exchange/%d", id), &user.ID)
	}
	return model.Comment{ID: commentID, ParentID: parent, Content: content, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), Author: model.Author{ID: user.ID, Username: user.Username, Nickname: user.Nickname, Avatar: user.Avatar}}, nil
}
func (s *Service) DeleteComment(ctx context.Context, user model.User, id int64) error {
	owner, err := s.Repo.CommentOwner(ctx, id)
	if err != nil {
		return missing(err, "评论不存在")
	}
	if !canManage(user, owner) {
		return fail(403, "不能删除这条评论")
	}
	return s.Repo.DeleteComment(ctx, id)
}

func (s *Service) LikeComment(ctx context.Context, user model.User, id int64) (Reaction, error) {
	active, count, owner, post, err := s.Repo.ToggleCommentLike(ctx, id, user.ID)
	if err != nil {
		return Reaction{}, missing(err, "评论不存在")
	}
	if active {
		s.notifyUser(ctx, owner, "interaction", "comment_liked", "评论收到点赞", user.Nickname+" 赞了你的评论", fmt.Sprintf("/exchange/%d#comment-%d", post, id), &user.ID)
	}
	return Reaction{Active: active, Count: count}, nil
}
