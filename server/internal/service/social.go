package service

import "context"

func (s *Service) SaveInterests(ctx context.Context, user int64, tags []string) error {
	if err := validateTags(&tags, false); err != nil {
		return err
	}
	return s.Repo.SaveInterests(ctx, user, tags)
}
func (s *Service) SetRestriction(ctx context.Context, user, target int64, kind string) error {
	if user == target || !contains(kind, "mute", "block", "none") {
		return fail(400, "无效的屏蔽设置")
	}
	if _, err := s.Repo.UserByID(ctx, target); err != nil {
		return missing(err, "用户不存在")
	}
	return s.Repo.SetRestriction(ctx, user, target, kind)
}
