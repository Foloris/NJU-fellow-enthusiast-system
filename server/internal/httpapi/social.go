package httpapi

import (
	"campus-fellow/server/internal/model"
	"net/http"
)

func (a *API) socialRoutes() {
	a.handle("GET /api/me/interests", "user", func(w http.ResponseWriter, r *http.Request, u model.User) error {
		tags, err := a.service.Repo.Interests(r.Context(), u.ID)
		if err != nil {
			return err
		}
		writeJSON(w, 200, tags)
		return nil
	})
	a.handle("PUT /api/me/interests", "user", func(w http.ResponseWriter, r *http.Request, u model.User) error {
		tags, err := decode[[]string](w, r)
		if err != nil {
			return err
		}
		if err = a.service.SaveInterests(r.Context(), u.ID, tags); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"兴趣已更新"})
		return nil
	})
	a.handle("GET /api/me/restrictions", "user", func(w http.ResponseWriter, r *http.Request, u model.User) error {
		items, err := a.service.Repo.Restrictions(r.Context(), u.ID)
		if err != nil {
			return err
		}
		writeJSON(w, 200, items)
		return nil
	})
	a.handle("PUT /api/me/restrictions/{id}", "user", func(w http.ResponseWriter, r *http.Request, u model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		in, err := decode[struct {
			Kind string `json:"kind"`
		}](w, r)
		if err != nil {
			return err
		}
		if err = a.service.SetRestriction(r.Context(), u.ID, id, in.Kind); err != nil {
			return err
		}
		writeJSON(w, 200, messageResponse{"设置已更新"})
		return nil
	})
	a.handle("POST /api/exchange/comments/{id}/like", "user", func(w http.ResponseWriter, r *http.Request, u model.User) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		result, err := a.service.LikeComment(r.Context(), u, id)
		if err != nil {
			return err
		}
		writeJSON(w, 200, result)
		return nil
	})
}
