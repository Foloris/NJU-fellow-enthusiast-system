package httpapi

import (
	"net"
	"net/http"
	"time"

	"campus-fellow/server/internal/model"
	"campus-fellow/server/internal/service"
)

func (a *API) routes() {
	a.handle("GET /api/auth/registration-config", "", func(w http.ResponseWriter, _ *http.Request, _ model.User) error {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, a.service.RegistrationSettings())
		return nil
	})
	a.handle("POST /api/auth/email-code", "", func(w http.ResponseWriter, r *http.Request, _ model.User) error {
		if err := a.throttle(r, "email-code", a.emailCodeLimit); err != nil {
			return err
		}
		in, err := decode[service.EmailCodeInput](w, r)
		if err != nil {
			return err
		}
		source, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			source = r.RemoteAddr
		}
		result, err := a.service.SendEmailCode(r.Context(), in.Email, source)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, result)
		return nil
	})
	a.handle("POST /api/auth/password-reset/code", "", func(w http.ResponseWriter, r *http.Request, _ model.User) error {
		if err := a.throttle(r, "password-reset-code", a.emailCodeLimit); err != nil {
			return err
		}
		in, err := decode[service.EmailCodeInput](w, r)
		if err != nil {
			return err
		}
		source, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			source = r.RemoteAddr
		}
		result, err := a.service.SendPasswordResetCode(r.Context(), in.Email, source)
		if err != nil {
			return err
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, result)
		return nil
	})
	a.handle("POST /api/auth/password-reset/confirm", "", func(w http.ResponseWriter, r *http.Request, _ model.User) error {
		in, err := decode[service.ResetPasswordInput](w, r)
		if err != nil {
			return err
		}
		if err := a.service.ResetPassword(r.Context(), in); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"密码已重置，请使用新密码登录"})
		return nil
	})
	a.handle("GET /api/health", "", func(w http.ResponseWriter, r *http.Request, _ model.User) error {
		if err := a.service.Health(r.Context()); err != nil {
			return err
		}
		writeJSON(w, 200, struct {
			OK   bool   `json:"ok"`
			Time string `json:"time"`
		}{true, time.Now().UTC().Format(time.RFC3339Nano)})
		return nil
	})
	a.handle("POST /api/auth/register", "", func(w http.ResponseWriter, r *http.Request, _ model.User) error {
		if err := a.throttle(r, "register", a.registerLimit); err != nil {
			return err
		}
		in, err := decode[service.RegisterInput](w, r)
		if err != nil {
			return err
		}
		user, err := a.service.Register(r.Context(), in)
		if err != nil {
			return err
		}
		return a.session(w, user, 201)
	})
	a.handle("POST /api/auth/login", "", func(w http.ResponseWriter, r *http.Request, _ model.User) error {
		if err := a.throttle(r, "login", a.loginLimit); err != nil {
			return err
		}
		in, err := decode[service.LoginInput](w, r)
		if err != nil {
			return err
		}
		user, err := a.service.Login(r.Context(), in)
		if err != nil {
			return err
		}
		return a.session(w, user, 200)
	})
	a.handle("POST /api/auth/logout", "", func(w http.ResponseWriter, _ *http.Request, _ model.User) error {
		a.cookie(w, "", true)
		writeJSON(w, 200, messageResponse{"已退出登录"})
		return nil
	})
	a.handle("GET /api/auth/me", "", func(w http.ResponseWriter, _ *http.Request, user model.User) error {
		var current *model.User
		if user.ID != 0 {
			current = &user
		}
		writeJSON(w, 200, userResponse{User: current})
		return nil
	})
	a.handle("PATCH /api/auth/me", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		in, err := decode[service.ProfileInput](w, r)
		if err != nil {
			return err
		}
		updated, err := a.service.UpdateProfile(r.Context(), user, in)
		if err != nil {
			return err
		}
		writeJSON(w, 200, userResponse{User: &updated})
		return nil
	})
	a.handle("POST /api/auth/change-password", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		in, err := decode[service.ChangePasswordInput](w, r)
		if err != nil {
			return err
		}
		updated, err := a.service.ChangePassword(r.Context(), user, in)
		if err != nil {
			return err
		}
		return a.session(w, updated, 200)
	})
	a.handle("GET /api/users/{id}/profile", "", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		profile, err := a.service.PublicProfile(r.Context(), user, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, profile)
		return nil
	})
	a.handle("GET /api/notifications/summary", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		summary, err := a.service.NotificationSummary(r.Context(), user)
		if err != nil {
			return err
		}
		writeJSON(w, 200, summary)
		return nil
	})
	a.handle("GET /api/notifications", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		q := r.URL.Query()
		page, err := a.service.Notifications(r.Context(), user, q.Get("category"), number(q.Get("page"), 1, 10000), number(q.Get("pageSize"), 20, 50))
		if err != nil {
			return err
		}
		writeJSON(w, 200, page)
		return nil
	})
	a.handle("POST /api/notifications/read-all", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		if err := a.service.MarkAllNotificationsRead(r.Context(), user); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"已全部标为已读"})
		return nil
	})
	a.handle("POST /api/notifications/{id}/read", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		if err := a.service.MarkNotificationRead(r.Context(), user, id); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"已标为已读"})
		return nil
	})
	a.handle("GET /api/favorites/mine", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		payload, err := a.service.MyFavorites(r.Context(), user)
		if err != nil {
			return err
		}
		writeJSON(w, 200, payload)
		return nil
	})
	a.handle("GET /api/users/{id}", "", func(w http.ResponseWriter, r *http.Request, viewer model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		ok, err := a.service.Repo.CanSee(r.Context(), viewer.ID, id, false)
		if err != nil {
			return err
		}
		if !ok {
			return &service.Error{Status: 404, Message: "用户不存在"}
		}
		user, err := a.service.PublicUser(r.Context(), id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, struct {
			User service.PublicUser `json:"user"`
		}{user})
		return nil
	})
	a.handle("GET /ws", "user", func(w http.ResponseWriter, r *http.Request, user model.User) error {
		// Upgrade writes its own HTTP error response; do not write JSON after hijacking.
		_ = a.hub.Serve(w, r, user.ID)
		return nil
	})
	a.handle("POST /api/uploads", "user", a.upload)
	a.handle("POST /api/uploads/audio", "user", a.uploadAudio)
	a.exchangeRoutes()
	a.mateRoutes()
	a.messageRoutes()
	a.adminRoutes()
}
