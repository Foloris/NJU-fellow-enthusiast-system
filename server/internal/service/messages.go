package service

import (
	"context"
	"regexp"
	"strings"

	"campus-fellow/server/internal/model"
)

var shareLinkPattern = regexp.MustCompile(`^/(mates|exchange)/[1-9][0-9]*$`)

type Event struct {
	Type           string              `json:"type"`
	ConversationID int64               `json:"conversationId,omitempty"`
	Message        *model.Message      `json:"message,omitempty"`
	Notification   *model.Notification `json:"notification,omitempty"`
	ReaderID       int64               `json:"readerId,omitempty"`
}
type Publisher interface {
	Publish(users []int64, event Event)
	Disconnect(user int64)
}
type MessagesResult struct {
	Items   []model.Message `json:"items"`
	HasMore bool            `json:"hasMore"`
}

func (s *Service) Messages(ctx context.Context, user model.User, id, before int64, limit int) (MessagesResult, error) {
	if _, err := s.Repo.Conversation(ctx, id, user.ID); err != nil {
		return MessagesResult{}, missing(err, "会话不存在")
	}
	items, err := s.Repo.Messages(ctx, id, before, limit)
	return MessagesResult{Items: items, HasMore: len(items) == limit}, err
}
func (s *Service) SendMessage(ctx context.Context, user model.User, id int64, in model.MessageInput) (model.Message, error) {
	c, err := s.Repo.Conversation(ctx, id, user.ID)
	if err != nil {
		return model.Message{}, missing(err, "会话不存在")
	}
	in.Type = strings.TrimSpace(in.Type)
	if in.Type == "" {
		in.Type = "text"
	}
	in.Content = strings.TrimSpace(in.Content)
	switch in.Type {
	case "text":
		if !length(in.Content, 1, 2000) {
			return model.Message{}, fail(400, "消息内容应为1—2000个字符")
		}
		in.MediaURL, in.MediaDuration = nil, nil
	case "image":
		if !validMediaURL(in.MediaURL) {
			return model.Message{}, fail(400, "图片地址不正确，请重新上传")
		}
		if !length(in.Content, 0, 2000) {
			return model.Message{}, fail(400, "图片说明不能超过2000个字符")
		}
		in.MediaDuration = nil
	case "audio":
		if !validMediaURL(in.MediaURL) {
			return model.Message{}, fail(400, "语音地址不正确，请重新录制")
		}
		if in.MediaDuration == nil || *in.MediaDuration < 1 || *in.MediaDuration > 120 {
			return model.Message{}, fail(400, "语音时长应在1—120秒之间")
		}
		if !length(in.Content, 0, 2000) {
			return model.Message{}, fail(400, "语音说明不能超过2000个字符")
		}
	case "share":
		if !validShareLink(in.MediaURL) {
			return model.Message{}, fail(400, "分享链接不正确")
		}
		if !length(in.Content, 1, 500) {
			return model.Message{}, fail(400, "分享标题应为1—500个字符")
		}
		in.MediaDuration = nil
	default:
		return model.Message{}, fail(400, "不支持的消息类型")
	}
	message, err := s.Repo.CreateMessage(ctx, id, user.ID, in)
	if err != nil {
		return message, err
	}
	if s.Events != nil {
		s.Events.Publish(c.MemberIDs, Event{Type: "message", ConversationID: id, Message: &message})
	}
	return message, nil
}

func validShareLink(url *string) bool {
	if url == nil {
		return false
	}
	value := strings.TrimSpace(*url)
	if !shareLinkPattern.MatchString(value) {
		return false
	}
	*url = value
	return true
}

func validMediaURL(url *string) bool {
	if url == nil {
		return false
	}
	value := strings.TrimSpace(*url)
	if !strings.HasPrefix(value, "/uploads/") || strings.Contains(value, "..") {
		return false
	}
	*url = value
	return true
}
func (s *Service) ReadMessages(ctx context.Context, user model.User, id int64) (int64, error) {
	c, err := s.Repo.Conversation(ctx, id, user.ID)
	if err != nil {
		return 0, missing(err, "会话不存在")
	}
	updated, err := s.Repo.ReadMessages(ctx, id, user.ID)
	if err == nil && s.Events != nil {
		s.Events.Publish(c.MemberIDs, Event{Type: "read", ConversationID: id, ReaderID: user.ID})
	}
	return updated, err
}
