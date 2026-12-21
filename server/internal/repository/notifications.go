package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"campus-fellow/server/internal/model"
)

func (r *Repository) CreateNotification(ctx context.Context, userID int64, category, kind, title, body, link string, actorID *int64) (model.Notification, bool, error) {
	if actorID != nil && (kind == "post_liked" || kind == "comment_liked") {
		existing, err := scanNotification(r.db.QueryRowContext(
			ctx,
			notificationSelect+"WHERE n.user_id=? AND n.actor_id=? AND n.kind=? AND n.link=? ORDER BY n.id DESC LIMIT 1",
			userID, *actorID, kind, link,
		))
		if err == nil {
			return existing, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return model.Notification{}, false, err
		}
	}
	result, err := r.db.ExecContext(ctx, `INSERT INTO notifications(user_id,category,kind,title,body,link,actor_id) VALUES (?,?,?,?,?,?,?)`,
		userID, category, kind, title, body, link, actorID)
	if err != nil {
		return model.Notification{}, false, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.Notification{}, false, err
	}
	item, err := r.notificationByID(ctx, id, userID)
	return item, err == nil, err
}

func scanNotification(row scanner) (model.Notification, error) {
	var n model.Notification
	var created time.Time
	var actorID sql.NullInt64
	var username, nickname, avatar sql.NullString
	err := row.Scan(&n.ID, &n.Category, &n.Kind, &n.Title, &n.Body, &n.Link, &n.IsRead, &created, &actorID, &username, &nickname, &avatar)
	if err != nil {
		return n, err
	}
	n.CreatedAt = timestamp(created)
	if actorID.Valid {
		n.Actor = &model.Author{
			ID:       actorID.Int64,
			Username: username.String,
			Nickname: nickname.String,
			Avatar:   optionalString(avatar),
		}
	}
	return n, nil
}

const notificationSelect = `SELECT n.id,n.category,n.kind,n.title,n.body,n.link,n.is_read,n.created_at,u.id,u.username,u.nickname,u.avatar
 FROM notifications n LEFT JOIN users u ON u.id=n.actor_id `

func (r *Repository) notificationByID(ctx context.Context, id, userID int64) (model.Notification, error) {
	return scanNotification(r.db.QueryRowContext(ctx, notificationSelect+"WHERE n.id=? AND n.user_id=?", id, userID))
}

func (r *Repository) ListNotifications(ctx context.Context, userID int64, category string, page, pageSize int) (model.Page[model.Notification], error) {
	where := "WHERE n.user_id=? AND " + allowed("n.user_id", "n.actor_id", false)
	args := []any{userID}
	if category != "" && category != "all" {
		where += " AND n.category=?"
		args = append(args, category)
	}
	result := model.Page[model.Notification]{Items: []model.Notification{}, Page: page, PageSize: pageSize}
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM notifications n "+where, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	params := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := r.db.QueryContext(ctx, notificationSelect+where+" ORDER BY n.is_read ASC, n.created_at DESC, n.id DESC LIMIT ? OFFSET ?", params...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}

func (r *Repository) MarkNotificationRead(ctx context.Context, userID, id int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, "UPDATE notifications SET is_read=1 WHERE id=? AND user_id=?", id, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) MarkAllNotificationsRead(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, "UPDATE notifications SET is_read=1 WHERE user_id=? AND is_read=0", userID)
	return err
}
