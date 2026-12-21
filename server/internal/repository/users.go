package repository

import (
	"context"
	"database/sql"
	"time"

	"campus-fellow/server/internal/model"
)

const userColumns = "id, username, password_hash, nickname, avatar, bio, role, status, token_version, created_at, (SELECT email FROM user_emails WHERE user_id=users.id)"

func scanUser(row scanner) (model.User, error) {
	var u model.User
	var avatar, email sql.NullString
	var created time.Time
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Nickname, &avatar, &u.Bio, &u.Role, &u.Status, &u.TokenVersion, &created, &email)
	u.Email = optionalString(email)
	u.Avatar = optionalString(avatar)
	u.CreatedAt = timestamp(created)
	return u, err
}

func (r *Repository) UserByID(ctx context.Context, id int64) (model.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE id = ?", id))
}
func (r *Repository) UserByUsername(ctx context.Context, name string) (model.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE username = ?", name))
}

func (r *Repository) UpdateProfile(ctx context.Context, id int64, nickname, bio string, avatar *string) (model.User, error) {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET nickname=?,bio=?,avatar=? WHERE id=?", nickname, bio, avatar, id)
	if err != nil {
		return model.User{}, err
	}
	return r.UserByID(ctx, id)
}

func (r *Repository) UpdatePassword(ctx context.Context, id int64, passwordHash string) (model.User, error) {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET password_hash=?,token_version=token_version+1 WHERE id=?", passwordHash, id)
	if err != nil {
		return model.User{}, err
	}
	return r.UserByID(ctx, id)
}

func (r *Repository) UserCounts(ctx context.Context, id int64) (exchanges, mates int, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM exchange_posts WHERE author_id=? AND status='published'), (SELECT COUNT(*) FROM mate_posts WHERE author_id=? AND status='published')`, id, id).Scan(&exchanges, &mates)
	return
}

func (r *Repository) NotificationSummary(ctx context.Context, userID int64) (model.NotificationSummary, error) {
	var s model.NotificationSummary
	err := r.db.QueryRowContext(ctx, `SELECT
	 (SELECT COUNT(*) FROM messages m JOIN conversations c ON c.id=m.conversation_id WHERE c.kind='direct' AND (c.user_a_id=? OR c.user_b_id=?) AND m.sender_id<>? AND m.read_at IS NULL AND `+allowed("c.user_a_id", "c.user_b_id", false)+`)
	 + (SELECT COUNT(*) FROM messages m JOIN conversations c ON c.id=m.conversation_id JOIN conversation_members cm ON cm.conversation_id=c.id AND cm.user_id=? WHERE c.kind='group' AND m.sender_id<>? AND (cm.last_read_at IS NULL OR m.created_at > cm.last_read_at)),
	 (SELECT COUNT(*) FROM applications a JOIN mate_posts p ON p.id=a.mate_post_id WHERE p.author_id=? AND p.status='published' AND a.status='pending' AND `+allowed("p.author_id", "a.applicant_id", false)+`),
	 (SELECT COUNT(*) FROM notifications n WHERE n.user_id=? AND n.is_read=0 AND `+allowed("n.user_id", "n.actor_id", false)+`)`,
		userID, userID, userID, userID, userID, userID, userID).Scan(&s.UnreadMessages, &s.PendingApplications, &s.UnreadNotifications)
	if err != nil {
		return s, err
	}
	s.TotalUnread = s.UnreadMessages + s.UnreadNotifications
	return s, nil
}

func banUser(ctx context.Context, tx *sql.Tx, id int64, status string) error {
	query := "UPDATE users SET status=? WHERE id=?"
	if status == "banned" {
		query = "UPDATE users SET status=?, token_version=token_version+1 WHERE id=?"
	}
	if _, err := tx.ExecContext(ctx, query, status, id); err != nil {
		return err
	}
	if status == "banned" {
		for _, table := range []string{"exchange_posts", "mate_posts"} {
			if _, err := tx.ExecContext(ctx, "UPDATE "+table+" SET status='removed' WHERE author_id=?", id); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Repository) SetUserStatus(ctx context.Context, id int64, status string) error {
	return r.transaction(ctx, func(tx *sql.Tx) error { return banUser(ctx, tx, id, status) })
}
