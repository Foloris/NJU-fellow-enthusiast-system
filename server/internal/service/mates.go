package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/repository"
)

func protectContact(p *model.Mate, user model.User) {
	p.IsOwner = user.ID != 0 && user.ID == p.AuthorID
	if !canManage(user, p.AuthorID) && (p.MyApplicationStatus == nil || *p.MyApplicationStatus != "accepted") {
		p.Contact = nil
		p.TeamNotice = nil
		p.MyConversationID = nil
		hint := "申请通过后可查看联系方式与集合公告，并开始私聊"
		p.ContactHint = &hint
	}
}
func (s *Service) Mates(ctx context.Context, user model.User, f model.Filter) (model.Page[model.Mate], error) {
	if err := validateTags(&f.Tags, false); err != nil {
		return model.Page[model.Mate]{}, err
	}
	if f.Mine && user.ID == 0 {
		return model.Page[model.Mate]{}, fail(401, "请先登录")
	}
	page, err := s.cachedMates(ctx, user, f)
	for i := range page.Items {
		protectContact(&page.Items[i], user)
	}
	return page, err
}
func (s *Service) Mate(ctx context.Context, user model.User, id int64) (model.Mate, error) {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return p, missing(err, "搭子帖子不存在")
	}
	if p.Status != "published" && !canManage(user, p.AuthorID) {
		return model.Mate{}, fail(404, "搭子帖子不存在或已被下架")
	}
	protectContact(&p, user)
	return p, nil
}
func (s *Service) CreateMate(ctx context.Context, user model.User, in model.MateInput) (int64, error) {
	if err := validateMate(&in); err != nil {
		return 0, err
	}
	id, err := s.Repo.CreateMate(ctx, user.ID, in)
	if err == nil {
		s.invalidateMatesCache(ctx)
	}
	return id, err
}
func (s *Service) UpdateMate(ctx context.Context, user model.User, id int64, in model.MateInput) error {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能修改自己发布的搭子")
	}
	if err := validateMate(&in); err != nil {
		return err
	}
	if err := s.Repo.UpdateMate(ctx, id, in); err != nil {
		return err
	}
	s.invalidateMatesCache(ctx)
	return nil
}
func (s *Service) DeleteMate(ctx context.Context, user model.User, id int64) error {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能删除自己发布的搭子")
	}
	if err := s.Repo.DeleteMate(ctx, id); err != nil {
		return err
	}
	s.invalidateMatesCache(ctx)
	return nil
}
func (s *Service) Apply(ctx context.Context, user model.User, id int64, message string) (int64, error) {
	message = strings.TrimSpace(message)
	if !length(message, 1, 500) {
		return 0, fail(400, "申请说明应为1—500个字符")
	}
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return 0, missing(err, "搭子帖子不存在或已停止招募")
	}
	if p.Status != "published" {
		return 0, fail(404, "搭子帖子不存在或已停止招募")
	}
	if p.IsCancelled {
		return 0, fail(409, "该搭子活动已取消")
	}
	if p.IsClosed {
		return 0, fail(409, "该搭子招募已满员或已结束")
	}
	if p.AuthorID == user.ID {
		return 0, fail(400, "不能申请自己发布的搭子")
	}
	application, err := s.Repo.Apply(ctx, id, user.ID, message)
	if errors.Is(err, repository.ErrAlreadyApplied) || repository.Duplicate(err) {
		return 0, fail(409, "你已经申请过这个搭子")
	}
	if err != nil {
		return 0, err
	}
	s.notifyUser(ctx, p.AuthorID, "recruitment", "mate_applied", "收到新的搭子申请",
		fmt.Sprintf("%s 申请加入「%s」：%s", user.Nickname, previewText(p.Title, 20), previewText(message, 40)),
		fmt.Sprintf("/mates/%d", id), &user.ID)
	s.invalidateMatesCache(ctx)
	return application, nil
}
func (s *Service) Applications(ctx context.Context, user model.User, id int64) ([]model.Application, error) {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return nil, missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return nil, fail(403, "只有发布者可以查看申请")
	}
	return s.Repo.Applications(ctx, id)
}

type ApplicationResult struct {
	Message        string `json:"message"`
	ConversationID *int64 `json:"conversationId"`
}

func (s *Service) RespondApplication(ctx context.Context, user model.User, id int64, action string) (ApplicationResult, error) {
	if !contains(action, "accept", "reject") {
		return ApplicationResult{}, fail(400, "无效的处理方式")
	}
	a, err := s.Repo.Application(ctx, id)
	if err != nil {
		return ApplicationResult{}, missing(err, "申请不存在")
	}
	if !canManage(user, a.OwnerID) {
		return ApplicationResult{}, fail(403, "只有发布者可以处理申请")
	}
	conversation, err := s.Repo.RespondApplication(ctx, a, action == "accept")
	if errors.Is(err, repository.ErrProcessed) {
		return ApplicationResult{}, fail(409, "这条申请已经处理过了")
	}
	if errors.Is(err, repository.ErrFull) {
		return ApplicationResult{}, fail(409, "招募人数已满，如需继续同意请先调大招募人数")
	}
	if err != nil {
		return ApplicationResult{}, err
	}
	title := "搭子邀请"
	if p, mateErr := s.Repo.Mate(ctx, a.MateID, user.ID); mateErr == nil {
		title = previewText(p.Title, 24)
	}
	message := "已拒绝申请"
	if action == "accept" {
		message = "已同意申请，可以开始私聊"
		s.notifyUser(ctx, a.ApplicantID, "recruitment", "application_accepted", "搭子申请已通过",
			fmt.Sprintf("你对「%s」的申请已通过，现在可以查看联系方式并开始私聊", title),
			fmt.Sprintf("/mates/%d", a.MateID), &user.ID)
	} else {
		s.notifyUser(ctx, a.ApplicantID, "recruitment", "application_rejected", "搭子申请未通过",
			fmt.Sprintf("你对「%s」的申请暂未通过，去看看其他同频搭子吧", title),
			fmt.Sprintf("/mates/%d", a.MateID), &user.ID)
	}
	s.invalidateMatesCache(ctx)
	return ApplicationResult{Message: message, ConversationID: conversation}, nil
}

func (s *Service) SetMateClosed(ctx context.Context, user model.User, id int64, closed bool) error {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能操作自己发布的搭子")
	}
	if p.IsCancelled {
		return fail(409, "已取消的活动无法重新开放招募")
	}
	if err := s.Repo.SetMateClosed(ctx, id, closed); err != nil {
		return err
	}
	s.invalidateMatesCache(ctx)
	return nil
}

func (s *Service) UpdateMateNotice(ctx context.Context, user model.User, id int64, notice *string) error {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能修改自己发布的搭子公告")
	}
	nullEmpty(&notice)
	if !optionalLength(notice, 500) {
		return fail(400, "集合公告不能超过500个字符")
	}
	if err := s.Repo.UpdateMateNotice(ctx, id, notice); err != nil {
		return err
	}
	s.invalidateMatesCache(ctx)
	if notice != nil {
		if members, err := s.Repo.AcceptedApplicantIDs(ctx, id); err == nil {
			for _, memberID := range members {
				s.notifyUser(ctx, memberID, "recruitment", "team_notice_updated", "集合公告已更新",
					fmt.Sprintf("「%s」更新了集合公告：%s", previewText(p.Title, 20), previewText(*notice, 45)),
					fmt.Sprintf("/mates/%d", id), &user.ID)
			}
		}
	}
	return nil
}

func (s *Service) WithdrawApplication(ctx context.Context, user model.User, id int64) error {
	ok, err := s.Repo.WithdrawApplication(ctx, id, user.ID)
	if err != nil {
		return err
	}
	if !ok {
		return fail(409, "只能撤回自己尚在待处理中的申请")
	}
	s.invalidateMatesCache(ctx)
	return nil
}

func (s *Service) LeaveMate(ctx context.Context, user model.User, id int64) error {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return missing(err, "搭子帖子不存在")
	}
	if p.Status != "published" {
		return fail(404, "搭子帖子不存在或已被下架")
	}
	ok, err := s.Repo.LeaveApplication(ctx, id, user.ID)
	if err != nil {
		return err
	}
	if !ok {
		return fail(409, "当前未加入该活动或已退出")
	}
	s.invalidateMatesCache(ctx)
	s.notifyUser(ctx, p.AuthorID, "recruitment", "member_left", "成员已退出活动",
		fmt.Sprintf("%s 已退出「%s」，已自动释放 1 个招募名额", user.Nickname, previewText(p.Title, 22)),
		fmt.Sprintf("/mates/%d", id), &user.ID)
	return nil
}

func (s *Service) CancelMate(ctx context.Context, user model.User, id int64, reason *string) error {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) {
		return fail(403, "只能取消自己发布的搭子活动")
	}
	if p.IsCancelled {
		return fail(409, "该活动已取消")
	}
	nullEmpty(&reason)
	if !optionalLength(reason, 200) {
		return fail(400, "取消原因不能超过200个字符")
	}
	members, err := s.Repo.CancelMate(ctx, id, reason)
	if errors.Is(err, repository.ErrProcessed) {
		return fail(409, "该活动已取消")
	}
	if err != nil {
		return err
	}
	s.invalidateMatesCache(ctx)
	body := fmt.Sprintf("发起人取消了活动「%s」", previewText(p.Title, 24))
	if reason != nil {
		body += "，原因：" + *reason
	}
	for _, memberID := range members {
		s.notifyUser(ctx, memberID, "system", "mate_cancelled", "搭子活动已取消", body, fmt.Sprintf("/mates/%d", id), &user.ID)
	}
	return nil
}

func (s *Service) ToggleMateFavorite(ctx context.Context, user model.User, id int64) (Reaction, error) {
	active, count, err := s.Repo.ToggleMateFavorite(ctx, id, user.ID)
	if err == nil {
		s.invalidateMatesCache(ctx)
	}
	return Reaction{Active: active, Count: count}, missing(err, "搭子帖子不存在或已被下架")
}

func (s *Service) MateTeam(ctx context.Context, user model.User, id int64) (model.MateTeamInfo, error) {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return model.MateTeamInfo{}, missing(err, "搭子帖子不存在")
	}
	if !canManage(user, p.AuthorID) && (p.MyApplicationStatus == nil || *p.MyApplicationStatus != "accepted") {
		return model.MateTeamInfo{}, fail(403, "仅发起人与已通过成员可查看成团信息")
	}
	return s.Repo.MateTeam(ctx, id, user.ID)
}

func (s *Service) JoinMateGroupChat(ctx context.Context, user model.User, id int64) (model.GroupChatInfo, error) {
	p, err := s.Repo.Mate(ctx, id, user.ID)
	if err != nil {
		return model.GroupChatInfo{}, missing(err, "搭子帖子不存在")
	}
	if p.Status != "published" && !canManage(user, p.AuthorID) {
		return model.GroupChatInfo{}, fail(404, "搭子帖子不存在或已被下架")
	}
	if p.AuthorID != user.ID && (p.MyApplicationStatus == nil || *p.MyApplicationStatus != "accepted") {
		return model.GroupChatInfo{}, fail(403, "仅发起人与已通过成员可加入活动群聊")
	}
	return s.Repo.JoinMateGroupChat(ctx, id, p.AuthorID, user.ID)
}

func (s *Service) LeaveMateGroupChat(ctx context.Context, user model.User, id int64) error {
	if _, err := s.Repo.Mate(ctx, id, user.ID); err != nil {
		return missing(err, "搭子帖子不存在")
	}
	return s.Repo.LeaveMateGroupChat(ctx, id, user.ID)
}
