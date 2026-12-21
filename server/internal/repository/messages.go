package repository

import (
	"context"
	"database/sql"
	"time"

	"campus-fellow/server/internal/model"
)

func (r *Repository) Conversation(ctx context.Context, id, user int64) (model.Conversation, error) {
	var c model.Conversation
	var matePostID sql.NullInt64
	err := r.db.QueryRowContext(ctx, "SELECT id,kind,mate_post_id,COALESCE(user_a_id,0),COALESCE(user_b_id,0) FROM conversations WHERE id=?", id).Scan(&c.ID, &c.Kind, &matePostID, &c.UserAID, &c.UserBID)
	if err != nil {
		return c, err
	}
	if matePostID.Valid {
		mid := matePostID.Int64
		c.MatePostID = &mid
	}
	if c.Kind == "group" {
		var member int
		if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM conversation_members WHERE conversation_id=? AND user_id=?", id, user).Scan(&member); err != nil {
			return c, err
		}
		if member == 0 {
			return c, sql.ErrNoRows
		}
		rows, err := r.db.QueryContext(ctx, "SELECT user_id FROM conversation_members WHERE conversation_id=?", id)
		if err != nil {
			return c, err
		}
		defer rows.Close()
		for rows.Next() {
			var uid int64
			if err := rows.Scan(&uid); err != nil {
				return c, err
			}
			c.MemberIDs = append(c.MemberIDs, uid)
		}
		c.MemberCount = len(c.MemberIDs)
		return c, rows.Err()
	}
	var directOK int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM conversations WHERE id=? AND (user_a_id=? OR user_b_id=?) AND "+allowed("user_a_id", "user_b_id", false), id, user, user).Scan(&directOK); err != nil {
		return c, err
	}
	if directOK == 0 {
		return c, sql.ErrNoRows
	}
	c.MemberIDs = []int64{c.UserAID, c.UserBID}
	return c, nil
}

func (r *Repository) Conversations(ctx context.Context, user int64) ([]model.Conversation, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT * FROM (
 SELECT c.id,'direct' AS kind,NULL AS mate_post_id,2 AS member_count,u.id AS other_id,u.username AS other_username,u.nickname AS other_nickname,u.avatar AS other_avatar,u.status AS other_status,
  COALESCE((SELECT CASE m.msg_type WHEN 'image' THEN '[图片]' WHEN 'audio' THEN '[语音]' WHEN 'share' THEN '[分享]' ELSE m.content END FROM messages m WHERE m.conversation_id=c.id ORDER BY m.id DESC LIMIT 1),'申请通过，发句问候吧') AS last_message,
  COALESCE((SELECT created_at FROM messages m WHERE m.conversation_id=c.id ORDER BY m.id DESC LIMIT 1),c.created_at) AS last_message_at,
  (SELECT COUNT(*) FROM messages m WHERE m.conversation_id=c.id AND m.sender_id<>? AND m.read_at IS NULL) AS unread_count,
  p.title AS post_title
  FROM conversations c JOIN users u ON u.id=CASE WHEN c.user_a_id=? THEN c.user_b_id ELSE c.user_a_id END
  JOIN applications a ON a.id=c.application_id JOIN mate_posts p ON p.id=a.mate_post_id
  WHERE c.kind='direct' AND (c.user_a_id=? OR c.user_b_id=?) AND `+allowed("c.user_a_id", "c.user_b_id", false)+`
 UNION ALL
 SELECT c.id,'group' AS kind,c.mate_post_id,(SELECT COUNT(*) FROM conversation_members cm2 WHERE cm2.conversation_id=c.id) AS member_count,0 AS other_id,'' AS other_username,'活动群聊' AS other_nickname,NULL AS other_avatar,'active' AS other_status,
  COALESCE((SELECT CASE m.msg_type WHEN 'image' THEN '[图片]' WHEN 'audio' THEN '[语音]' WHEN 'share' THEN '[分享]' ELSE m.content END FROM messages m WHERE m.conversation_id=c.id ORDER BY m.id DESC LIMIT 1),'你已加入活动群聊，打个招呼吧') AS last_message,
  COALESCE((SELECT created_at FROM messages m WHERE m.conversation_id=c.id ORDER BY m.id DESC LIMIT 1),cm.joined_at) AS last_message_at,
  (SELECT COUNT(*) FROM messages m WHERE m.conversation_id=c.id AND m.sender_id<>? AND (cm.last_read_at IS NULL OR m.created_at > cm.last_read_at)) AS unread_count,
  p.title AS post_title
  FROM conversations c JOIN conversation_members cm ON cm.conversation_id=c.id AND cm.user_id=?
  JOIN mate_posts p ON p.id=c.mate_post_id
  WHERE c.kind='group'
) t ORDER BY t.last_message_at DESC, t.id DESC`, user, user, user, user, user, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Conversation{}
	for rows.Next() {
		var c model.Conversation
		var matePostID sql.NullInt64
		var avatar sql.NullString
		var last time.Time
		if err := rows.Scan(&c.ID, &c.Kind, &matePostID, &c.MemberCount, &c.OtherUser.ID, &c.OtherUser.Username, &c.OtherUser.Nickname, &avatar, &c.OtherUser.Status, &c.LastMessage, &last, &c.UnreadCount, &c.PostTitle); err != nil {
			return nil, err
		}
		if matePostID.Valid {
			mid := matePostID.Int64
			c.MatePostID = &mid
		}
		c.OtherUser.Avatar = optionalString(avatar)
		c.LastMessageAt = timestamp(last)
		items = append(items, c)
	}
	return items, rows.Err()
}

const messageSelect = `SELECT m.id,m.msg_type,m.content,m.media_url,m.media_duration,m.created_at,m.read_at,u.id,u.nickname,u.avatar FROM messages m JOIN users u ON u.id=m.sender_id `

func scanMessage(row scanner) (model.Message, error) {
	var m model.Message
	var mediaURL sql.NullString
	var mediaDuration sql.NullInt64
	var created time.Time
	var read sql.NullTime
	var avatar sql.NullString
	err := row.Scan(&m.ID, &m.Type, &m.Content, &mediaURL, &mediaDuration, &created, &read, &m.Sender.ID, &m.Sender.Nickname, &avatar)
	m.MediaURL = optionalString(mediaURL)
	if mediaDuration.Valid {
		value := int(mediaDuration.Int64)
		m.MediaDuration = &value
	}
	m.CreatedAt = timestamp(created)
	m.ReadAt = optionalTime(read)
	m.Sender.Avatar = optionalString(avatar)
	return m, err
}
func (r *Repository) Messages(ctx context.Context, id, before int64, limit int) ([]model.Message, error) {
	query := messageSelect + " WHERE m.conversation_id=?"
	args := []any{id}
	if before > 0 {
		query += " AND m.id<?"
		args = append(args, before)
	}
	args = append(args, limit)
	rows, err := r.db.QueryContext(ctx, query+" ORDER BY m.id DESC LIMIT ?", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Message{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	return items, rows.Err()
}
func (r *Repository) CreateMessage(ctx context.Context, conversation, user int64, in model.MessageInput) (model.Message, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO messages(conversation_id,sender_id,msg_type,content,media_url,media_duration) VALUES (?,?,?,?,?,?)", conversation, user, in.Type, in.Content, in.MediaURL, in.MediaDuration)
	if err != nil {
		return model.Message{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return model.Message{}, err
	}
	return scanMessage(r.db.QueryRowContext(ctx, messageSelect+" WHERE m.id=?", id))
}
func (r *Repository) ReadMessages(ctx context.Context, conversation, user int64) (int64, error) {
	var kind string
	if err := r.db.QueryRowContext(ctx, "SELECT kind FROM conversations WHERE id=?", conversation).Scan(&kind); err != nil {
		return 0, err
	}
	if kind == "group" {
		result, err := r.db.ExecContext(ctx, "UPDATE conversation_members SET last_read_at=CURRENT_TIMESTAMP(3) WHERE conversation_id=? AND user_id=?", conversation, user)
		if err != nil {
			return 0, err
		}
		return result.RowsAffected()
	}
	result, err := r.db.ExecContext(ctx, "UPDATE messages SET read_at=CURRENT_TIMESTAMP(3) WHERE conversation_id=? AND sender_id<>? AND read_at IS NULL", conversation, user)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
