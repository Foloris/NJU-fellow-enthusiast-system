package httpapi

import (
	"net/http"

	"campus-fellow/server/internal/model"
)

func (a *API) mateRoutes() {
	a.handle("GET /api/mates", "", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		page, err := a.service.Mates(r.Context(), user, filter(r))
		if err != nil {
			return err
		}
		writeJSON(w, 200, page)
		return nil
	})
	a.handle("GET /api/mates/{id}", "", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		post, err := a.service.Mate(r.Context(), user, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, struct {
			Post model.Mate `json:"post"`
		}{post})
		return nil
	})
	a.handle("POST /api/mates", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		in, err := decode[model.MateInput](w, r)
		if err != nil {
			return err
		}
		id, err := a.service.CreateMate(r.Context(), user, in)
		if err != nil {
			return err
		}
		writeJSON(w, 201, idResponse{ID: id})
		return nil
	})
	a.handle("PATCH /api/mates/{id}", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[model.MateInput](w, r)
		if err != nil {
			return err
		}
		if err = a.service.UpdateMate(r.Context(), user, id, in); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"搭子帖子已更新"})
		return nil
	})
	a.handle("DELETE /api/mates/{id}", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		if err = a.service.DeleteMate(r.Context(), user, id); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"搭子帖子已删除"})
		return nil
	})
	a.handle("POST /api/mates/{id}/apply", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[struct {
			Message string `json:"message"`
		}](w, r)
		if err != nil {
			return err
		}
		application, err := a.service.Apply(r.Context(), user, id, in.Message)
		if err != nil {
			return err
		}
		writeJSON(w, 201, idResponse{ID: application, Message: "申请已发送，等待发布者回应"})
		return nil
	})
	a.handle("GET /api/mates/{id}/applications", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		items, err := a.service.Applications(r.Context(), user, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, model.List[model.Application]{Items: items})
		return nil
	})
	a.handle("GET /api/mates/applications/mine", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		items, err := a.service.MyApplications(r.Context(), user, r.URL.Query().Get("scope") == "received")
		if err != nil {
			return err
		}
		writeJSON(w, 200, model.List[model.MyApplication]{Items: items})
		return nil
	})
	a.handle("PATCH /api/mates/applications/{id}", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[struct {
			Action string `json:"action"`
		}](w, r)
		if err != nil {
			return err
		}
		result, err := a.service.RespondApplication(r.Context(), user, id, in.Action)
		if err != nil {
			return err
		}
		writeJSON(w, 200, result)
		return nil
	})
	a.handle("DELETE /api/mates/applications/{id}", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		if err = a.service.WithdrawApplication(r.Context(), user, id); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"已撤回申请"})
		return nil
	})
	a.handle("POST /api/mates/{id}/close", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[struct {
			Closed bool `json:"closed"`
		}](w, r)
		if err != nil {
			return err
		}
		if err = a.service.SetMateClosed(r.Context(), user, id, in.Closed); err != nil {
			return err
		}
		if in.Closed {
			writeJSON(w, 200, messageResponse{"已结束招募"})
		} else {
			writeJSON(w, 200, messageResponse{"已重新开放招募"})
		}
		return nil
	})
	a.handle("PUT /api/mates/{id}/notice", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[struct {
			TeamNotice *string `json:"teamNotice"`
		}](w, r)
		if err != nil {
			return err
		}
		if err = a.service.UpdateMateNotice(r.Context(), user, id, in.TeamNotice); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"集合公告已更新"})
		return nil
	})
	a.handle("POST /api/mates/{id}/leave", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		if err = a.service.LeaveMate(r.Context(), user, id); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"已退出该活动，招募名额已释放"})
		return nil
	})
	a.handle("POST /api/mates/{id}/cancel", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[struct {
			Reason *string `json:"reason"`
		}](w, r)
		if err != nil {
			return err
		}
		if err = a.service.CancelMate(r.Context(), user, id, in.Reason); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"活动已取消，已通知相关成员"})
		return nil
	})
	a.handle("POST /api/mates/{id}/favorite", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		result, err := a.service.ToggleMateFavorite(r.Context(), user, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, result)
		return nil
	})
	a.handle("GET /api/mates/{id}/team", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		info, err := a.service.MateTeam(r.Context(), user, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, info)
		return nil
	})
	a.handle("POST /api/mates/{id}/group-chat/join", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		info, err := a.service.JoinMateGroupChat(r.Context(), user, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, info)
		return nil
	})
	a.handle("POST /api/mates/{id}/group-chat/leave", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		if err = a.service.LeaveMateGroupChat(r.Context(), user, id); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"已退出活动群聊，不影响你的活动报名名额"})
		return nil
	})
	a.handle("POST /api/mates/{id}/report", "user", a.report("mate"))
}
