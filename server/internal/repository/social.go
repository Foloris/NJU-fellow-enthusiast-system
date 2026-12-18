package repository

import (
	"context"
	"database/sql"
	"encoding/json"
)

// Arguments are trusted SQL column names or parameter markers.
func allowed(viewer, author string, includeMuted bool) string {
	own := "b.user_id=" + viewer + " AND b.target_id=" + author
	if !includeMuted {
		own += " AND b.kind='block'"
	}
	return " NOT EXISTS (SELECT 1 FROM user_restrictions b WHERE (" + own + ") OR (b.user_id=" + author + " AND b.target_id=" + viewer + " AND b.kind='block')) "
}

func (r *Repository) CanSee(ctx context.Context, viewer, author int64, includeMuted bool) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, "SELECT "+allowed("?", "?", includeMuted), viewer, author, author, viewer).Scan(&ok)
	return ok, err
}

func (r *Repository) Interests(ctx context.Context, user int64) ([]string, error) {
	var raw []byte
	tags := []string{}
	err := r.db.QueryRowContext(ctx, "SELECT tags FROM user_interests WHERE user_id=?", user).Scan(&raw)
	if err == sql.ErrNoRows {
		return tags, nil
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(raw, &tags)
	return tags, err
}

func (r *Repository) SaveInterests(ctx context.Context, user int64, tags []string) error {
	if len(tags) == 0 {
		tags = []string{}
	}
	data, err := json.Marshal(tags)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "INSERT INTO user_interests(user_id,tags) VALUES (?,?) ON DUPLICATE KEY UPDATE tags=?", user, data, data)
	return err
}

type Restriction struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Username string `json:"username"`
	Kind     string `json:"kind"`
}

func (r *Repository) Restrictions(ctx context.Context, user int64) ([]Restriction, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT u.id,u.nickname,u.username,b.kind FROM user_restrictions b JOIN users u ON u.id=b.target_id WHERE b.user_id=? ORDER BY u.id", user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Restriction{}
	for rows.Next() {
		var item Restriction
		if err := rows.Scan(&item.ID, &item.Nickname, &item.Username, &item.Kind); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) SetRestriction(ctx context.Context, user, target int64, kind string) error {
	if kind == "none" {
		_, err := r.db.ExecContext(ctx, "DELETE FROM user_restrictions WHERE user_id=? AND target_id=?", user, target)
		return err
	}
	_, err := r.db.ExecContext(ctx, "INSERT INTO user_restrictions(user_id,target_id,kind) VALUES (?,?,?) ON DUPLICATE KEY UPDATE kind=?", user, target, kind, kind)
	return err
}
