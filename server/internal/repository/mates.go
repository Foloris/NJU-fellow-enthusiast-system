package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"campus-fellow/server/internal/model"
)

var ErrProcessed = errors.New("record already processed")

const mateSelect = `SELECT p.id,p.author_id,p.title,p.tags,p.details,p.image_url,p.location,p.campus,p.capacity,p.contact,p.duration,p.is_long_term,p.event_start_at,p.event_end_at,p.deadline,p.notes,p.team_notice,p.status,p.closed_at,p.cancelled_at,p.cancel_reason,p.created_at,p.updated_at,
 (SELECT COUNT(*) FROM applications a WHERE a.mate_post_id=p.id AND a.status<>'left'),
 (SELECT COUNT(*) FROM applications a WHERE a.mate_post_id=p.id AND a.status='accepted'),
 (SELECT a.status FROM applications a WHERE a.mate_post_id=p.id AND a.applicant_id=?),
 (SELECT c.id FROM applications a JOIN conversations c ON c.application_id=a.id WHERE a.mate_post_id=p.id AND a.applicant_id=? AND a.status='accepted' LIMIT 1),
 (SELECT COUNT(*) FROM mate_favorites mf WHERE mf.mate_post_id=p.id),
 EXISTS(SELECT 1 FROM mate_favorites mf WHERE mf.mate_post_id=p.id AND mf.user_id=?),
 u.id,u.username,u.nickname,u.avatar FROM mate_posts p JOIN users u ON u.id=p.author_id `

func scanMate(row scanner) (model.Mate, error) {
	var p model.Mate
	var tags string
	var image, location, campus, notes, teamNotice, cancelReason, status, avatar sql.NullString
	var eventStartAt, eventEndAt, deadline, closedAt, cancelledAt sql.NullTime
	var myConversation sql.NullInt64
	var created, updated time.Time
	var contact string
	err := row.Scan(&p.ID, &p.AuthorID, &p.Title, &tags, &p.Details, &image, &location, &campus, &p.Capacity, &contact, &p.Duration, &p.IsLongTerm, &eventStartAt, &eventEndAt, &deadline, &notes, &teamNotice, &p.Status, &closedAt, &cancelledAt, &cancelReason, &created, &updated, &p.ApplicationCount, &p.AcceptedCount, &status, &myConversation, &p.FavoriteCount, &p.Favorited, &p.Author.ID, &p.Author.Username, &p.Author.Nickname, &avatar)
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal([]byte(tags), &p.Tags); err != nil {
		return p, err
	}
	if p.Tags == nil {
		p.Tags = []string{}
	}
	p.ImageURL = optionalString(image)
	p.Location = optionalString(location)
	p.Campus = optionalString(campus)
	p.EventStartAt = optionalTime(eventStartAt)
	p.EventEndAt = optionalTime(eventEndAt)
	p.Deadline = optionalTime(deadline)
	p.Notes = optionalString(notes)
	p.TeamNotice = optionalString(teamNotice)
	p.ClosedAt = optionalTime(closedAt)
	p.CancelledAt = optionalTime(cancelledAt)
	p.CancelReason = optionalString(cancelReason)
	p.MyApplicationStatus = optionalString(status)
	if myConversation.Valid {
		convID := myConversation.Int64
		p.MyConversationID = &convID
	}
	p.Author.Avatar = optionalString(avatar)
	p.Contact = &contact
	p.CreatedAt = timestamp(created)
	p.UpdatedAt = timestamp(updated)
	now := time.Now().UTC()
	if eventEndAt.Valid {
		p.IsEnded = now.After(eventEndAt.Time.UTC())
	} else if eventStartAt.Valid && !p.IsLongTerm {
		p.IsEnded = now.After(eventStartAt.Time.UTC().Add(4 * time.Hour))
	}
	p.IsCancelled = cancelledAt.Valid
	expired := deadline.Valid && now.After(deadline.Time.UTC())
	p.IsClosed = closedAt.Valid || cancelledAt.Valid || p.IsEnded || p.AcceptedCount >= p.Capacity || expired
	return p, nil
}

func (r *Repository) Mates(ctx context.Context, viewer int64, f model.Filter) (model.Page[model.Mate], error) {
	conditions := []string{allowed("?", "p.author_id", true)}
	args := []any{viewer, viewer}
	if f.Mine {
		conditions = append(conditions, "p.author_id=?")
		args = append(args, viewer)
	} else if f.AuthorID > 0 {
		conditions = append(conditions, "p.author_id=?", "p.status='published'", "u.status='active'")
		args = append(args, f.AuthorID)
	} else {
		conditions = append(conditions, "p.status='published'", "u.status='active'")
	}
	if f.Campus != "" {
		conditions = append(conditions, "p.campus=?")
		args = append(args, f.Campus)
	}
	if f.OpenOnly {
		conditions = append(conditions,
			"p.closed_at IS NULL",
			"p.cancelled_at IS NULL",
			"(p.deadline IS NULL OR p.deadline > UTC_TIMESTAMP(3))",
			"(p.event_end_at IS NULL OR p.event_end_at > UTC_TIMESTAMP(3))",
			"(p.event_end_at IS NOT NULL OR p.is_long_term = 1 OR p.event_start_at IS NULL OR DATE_ADD(p.event_start_at, INTERVAL 4 HOUR) > UTC_TIMESTAMP(3))",
			"(SELECT COUNT(*) FROM applications a WHERE a.mate_post_id=p.id AND a.status='accepted') < p.capacity",
		)
	}
	switch f.TimeRange {
	case "today":
		conditions = append(conditions, "p.created_at >= UTC_TIMESTAMP(3) - INTERVAL 1 DAY")
	case "week":
		conditions = append(conditions, "p.created_at >= UTC_TIMESTAMP(3) - INTERVAL 7 DAY")
	}
	const overlapEndExpr = "COALESCE(p.event_end_at, CASE WHEN p.is_long_term=1 THEN DATE_ADD(p.event_start_at, INTERVAL 28 DAY) ELSE DATE_ADD(p.event_start_at, INTERVAL 4 HOUR) END)"
	if f.EventDate != "" {
		cst := time.FixedZone("CST", 8*3600)
		if d, err := time.ParseInLocation("2006-01-02", f.EventDate, cst); err == nil {
			rangeStart := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, cst)
			rangeEnd := rangeStart.AddDate(0, 0, 1)
			conditions = append(conditions, "p.event_start_at IS NOT NULL", "p.event_start_at < ?", overlapEndExpr+" >= ?")
			args = append(args, rangeEnd.UTC(), rangeStart.UTC())
		}
	} else if f.EventRange == "long_term" {
		conditions = append(conditions, "(p.is_long_term = 1 OR (p.event_start_at IS NOT NULL AND p.event_end_at IS NOT NULL AND TIMESTAMPDIFF(DAY, p.event_start_at, p.event_end_at) >= 7) OR CAST(p.tags AS CHAR) LIKE '%长期%')")
	} else if f.EventRange != "" {
		cst := time.FixedZone("CST", 8*3600)
		nowCST := time.Now().In(cst)
		todayStart := time.Date(nowCST.Year(), nowCST.Month(), nowCST.Day(), 0, 0, 0, 0, cst)
		var rangeStart, rangeEnd time.Time
		switch f.EventRange {
		case "today":
			rangeStart, rangeEnd = todayStart, todayStart.AddDate(0, 0, 1)
		case "tomorrow":
			rangeStart, rangeEnd = todayStart.AddDate(0, 0, 1), todayStart.AddDate(0, 0, 2)
		case "week":
			rangeStart, rangeEnd = todayStart, todayStart.AddDate(0, 0, 7)
		case "weekend":
			wd := nowCST.Weekday()
			var satStart time.Time
			if wd == time.Sunday {
				satStart = todayStart.AddDate(0, 0, -1)
			} else if wd == time.Saturday {
				satStart = todayStart
			} else {
				satStart = todayStart.AddDate(0, 0, int(time.Saturday-wd))
			}
			rangeStart, rangeEnd = satStart, satStart.AddDate(0, 0, 2)
		}
		if !rangeStart.IsZero() {
			conditions = append(conditions, "p.event_start_at IS NOT NULL", "p.event_start_at < ?", overlapEndExpr+" >= ?")
			args = append(args, rangeEnd.UTC(), rangeStart.UTC())
		}
	}
	if f.Query != "" {
		conditions = append(conditions, "(p.title LIKE ? OR p.details LIKE ? OR CAST(p.tags AS CHAR) LIKE ? OR p.location LIKE ?)")
		for range 4 {
			args = append(args, "%"+f.Query+"%")
		}
	}

	match, matchArgs, order, rankArgs := tagSearch(f.Tags)
	if f.Recommended && viewer > 0 && len(f.Tags) == 0 {
		tags, err := r.Interests(ctx, viewer)
		if err != nil {
			return model.Page[model.Mate]{}, err
		}
		_, _, order, rankArgs = tagSearch(tags)
	}
	if match != "" {
		conditions = append(conditions, match)
		args = append(args, matchArgs...)
	}
	where := "WHERE " + strings.Join(conditions, " AND ")
	page := model.Page[model.Mate]{Items: []model.Mate{}, Page: f.Page, PageSize: f.PageSize}
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mate_posts p JOIN users u ON u.id=p.author_id "+where, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	params := append([]any{viewer, viewer, viewer}, args...)
	params = append(params, rankArgs...)
	params = append(params, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := r.db.QueryContext(ctx, mateSelect+where+" ORDER BY "+order+"p.created_at DESC,p.id DESC LIMIT ? OFFSET ?", params...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanMate(rows)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, p)
	}
	return page, rows.Err()
}
func (r *Repository) Mate(ctx context.Context, id, viewer int64) (model.Mate, error) {
	return scanMate(r.db.QueryRowContext(ctx, mateSelect+" WHERE p.id=? AND "+allowed("?", "p.author_id", false), viewer, viewer, viewer, id, viewer, viewer))
}
func parseDateTime(raw *string) *time.Time {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	s := strings.TrimSpace(*raw)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		u := t.UTC()
		return &u
	}
	cst := time.FixedZone("CST", 8*3600)
	if t, err := time.ParseInLocation("2006-01-02T15:04", s, cst); err == nil {
		u := t.UTC()
		return &u
	}
	return nil
}

func (r *Repository) CreateMate(ctx context.Context, author int64, in model.MateInput) (int64, error) {
	tags, err := json.Marshal(in.Tags)
	if err != nil {
		return 0, err
	}
	eventStartAt := parseDateTime(in.EventStartAt)
	eventEndAt := parseDateTime(in.EventEndAt)
	deadline := parseDateTime(in.Deadline)
	result, err := r.db.ExecContext(ctx, `INSERT INTO mate_posts(author_id,title,tags,details,image_url,location,campus,capacity,contact,duration,is_long_term,event_start_at,event_end_at,deadline,notes,team_notice) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, author, in.Title, string(tags), in.Details, in.ImageURL, in.Location, in.Campus, in.Capacity, in.Contact, in.Duration, in.IsLongTerm, eventStartAt, eventEndAt, deadline, in.Notes, in.TeamNotice)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
func (r *Repository) UpdateMate(ctx context.Context, id int64, in model.MateInput) error {
	tags, err := json.Marshal(in.Tags)
	if err != nil {
		return err
	}
	eventStartAt := parseDateTime(in.EventStartAt)
	eventEndAt := parseDateTime(in.EventEndAt)
	deadline := parseDateTime(in.Deadline)
	_, err = r.db.ExecContext(ctx, `UPDATE mate_posts SET title=?,tags=?,details=?,image_url=?,location=?,campus=?,capacity=?,contact=?,duration=?,is_long_term=?,event_start_at=?,event_end_at=?,deadline=?,notes=?,team_notice=?,updated_at=CURRENT_TIMESTAMP(3) WHERE id=?`, in.Title, string(tags), in.Details, in.ImageURL, in.Location, in.Campus, in.Capacity, in.Contact, in.Duration, in.IsLongTerm, eventStartAt, eventEndAt, deadline, in.Notes, in.TeamNotice, id)
	return err
}
func (r *Repository) SetMateClosed(ctx context.Context, id int64, closed bool) error {
	if closed {
		_, err := r.db.ExecContext(ctx, "UPDATE mate_posts SET closed_at=CURRENT_TIMESTAMP(3) WHERE id=?", id)
		return err
	}
	_, err := r.db.ExecContext(ctx, "UPDATE mate_posts SET closed_at=NULL WHERE id=?", id)
	return err
}
func (r *Repository) UpdateMateNotice(ctx context.Context, id int64, notice *string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE mate_posts SET team_notice=?,updated_at=CURRENT_TIMESTAMP(3) WHERE id=?", notice, id)
	return err
}
func (r *Repository) WithdrawApplication(ctx context.Context, id, applicant int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, "DELETE FROM applications WHERE id=? AND applicant_id=? AND status='pending'", id, applicant)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
func (r *Repository) DeleteMate(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM mate_posts WHERE id=?", id)
	return err
}

var ErrAlreadyApplied = errors.New("already applied")

func (r *Repository) Apply(ctx context.Context, post, user int64, message string) (int64, error) {
	var appID int64
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		var existingID int64
		var existingStatus string
		err := tx.QueryRowContext(ctx, "SELECT id,status FROM applications WHERE mate_post_id=? AND applicant_id=? FOR UPDATE", post, user).Scan(&existingID, &existingStatus)
		if err == nil {
			if existingStatus != "left" {
				return ErrAlreadyApplied
			}
			if _, err := tx.ExecContext(ctx, "UPDATE applications SET message=?,status='pending',created_at=CURRENT_TIMESTAMP(3),responded_at=NULL WHERE id=?", message, existingID); err != nil {
				return err
			}
			appID = existingID
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		result, err := tx.ExecContext(ctx, "INSERT INTO applications(mate_post_id,applicant_id,message) VALUES (?,?,?)", post, user, message)
		if err != nil {
			return err
		}
		appID, err = result.LastInsertId()
		return err
	})
	return appID, err
}

func (r *Repository) LeaveApplication(ctx context.Context, post, applicant int64) (bool, error) {
	var left bool
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE applications SET status='left',responded_at=CURRENT_TIMESTAMP(3) WHERE mate_post_id=? AND applicant_id=? AND status='accepted'", post, applicant)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n > 0 {
			left = true
			if _, err := tx.ExecContext(ctx, "DELETE cm FROM conversation_members cm JOIN conversations c ON c.id=cm.conversation_id WHERE c.kind='group' AND c.mate_post_id=? AND cm.user_id=?", post, applicant); err != nil {
				return err
			}
		}
		return nil
	})
	return left, err
}

func (r *Repository) MateTeam(ctx context.Context, mateID, viewerID int64) (model.MateTeamInfo, error) {
	info := model.MateTeamInfo{Members: []model.Author{}}
	rows, err := r.db.QueryContext(ctx, `SELECT u.id,u.username,u.nickname,u.avatar FROM mate_posts p JOIN users u ON u.id=p.author_id WHERE p.id=?
 UNION
 SELECT u.id,u.username,u.nickname,u.avatar FROM applications a JOIN users u ON u.id=a.applicant_id WHERE a.mate_post_id=? AND a.status='accepted'`, mateID, mateID)
	if err != nil {
		return info, err
	}
	defer rows.Close()
	for rows.Next() {
		var m model.Author
		var avatar sql.NullString
		if err := rows.Scan(&m.ID, &m.Username, &m.Nickname, &avatar); err != nil {
			return info, err
		}
		m.Avatar = optionalString(avatar)
		info.Members = append(info.Members, m)
	}
	if err := rows.Err(); err != nil {
		return info, err
	}
	var convID sql.NullInt64
	var joined int
	var memberCount int
	err = r.db.QueryRowContext(ctx, `SELECT c.id,
 (SELECT COUNT(*) FROM conversation_members cm WHERE cm.conversation_id=c.id AND cm.user_id=?),
 (SELECT COUNT(*) FROM conversation_members cm WHERE cm.conversation_id=c.id)
 FROM conversations c WHERE c.kind='group' AND c.mate_post_id=?`, viewerID, mateID).Scan(&convID, &joined, &memberCount)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return info, err
	}
	if convID.Valid {
		id := convID.Int64
		info.GroupChat.ConversationID = &id
		info.GroupChat.Joined = joined > 0
		info.GroupChat.MemberCount = memberCount
	}
	return info, nil
}

func (r *Repository) JoinMateGroupChat(ctx context.Context, mateID, ownerID, userID int64) (model.GroupChatInfo, error) {
	var info model.GroupChatInfo
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		var convID int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM conversations WHERE kind='group' AND mate_post_id=? FOR UPDATE", mateID).Scan(&convID)
		if errors.Is(err, sql.ErrNoRows) {
			res, err := tx.ExecContext(ctx, "INSERT INTO conversations(kind,application_id,mate_post_id,user_a_id,user_b_id) VALUES ('group',NULL,?,?,?)", mateID, ownerID, ownerID)
			if err != nil {
				return err
			}
			convID, err = res.LastInsertId()
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT IGNORE INTO conversation_members(conversation_id,user_id) VALUES (?,?)", convID, userID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM conversation_members WHERE conversation_id=?", convID).Scan(&count); err != nil {
			return err
		}
		info = model.GroupChatInfo{ConversationID: &convID, Joined: true, MemberCount: count}
		return nil
	})
	return info, err
}

func (r *Repository) LeaveMateGroupChat(ctx context.Context, mateID, userID int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE cm FROM conversation_members cm JOIN conversations c ON c.id=cm.conversation_id WHERE c.kind='group' AND c.mate_post_id=? AND cm.user_id=?", mateID, userID)
	return err
}

func (r *Repository) CancelMate(ctx context.Context, post int64, reason *string) ([]int64, error) {
	var memberIDs []int64
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE mate_posts SET cancelled_at=CURRENT_TIMESTAMP(3),closed_at=COALESCE(closed_at,CURRENT_TIMESTAMP(3)),cancel_reason=?,updated_at=CURRENT_TIMESTAMP(3) WHERE id=? AND cancelled_at IS NULL", reason, post)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrProcessed
		}
		rows, err := tx.QueryContext(ctx, "SELECT DISTINCT applicant_id FROM applications WHERE mate_post_id=? AND status IN ('accepted','pending')", post)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var uid int64
			if err := rows.Scan(&uid); err != nil {
				return err
			}
			memberIDs = append(memberIDs, uid)
		}
		return rows.Err()
	})
	return memberIDs, err
}

func (r *Repository) AcceptedApplicantIDs(ctx context.Context, post int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT applicant_id FROM applications WHERE mate_post_id=? AND status='accepted'", post)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		ids = append(ids, uid)
	}
	return ids, rows.Err()
}

func (r *Repository) ToggleMateFavorite(ctx context.Context, post, user int64) (active bool, count int, err error) {
	err = r.transaction(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM mate_posts WHERE id=? AND status='published' AND "+allowed("?", "author_id", false)+" FOR UPDATE", post, user, user).Scan(&id); err != nil {
			return err
		}
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM mate_favorites WHERE mate_post_id=? AND user_id=?", post, user).Scan(&exists); err != nil {
			return err
		}
		active = exists == 0
		if active {
			if _, err := tx.ExecContext(ctx, "INSERT INTO mate_favorites(mate_post_id,user_id) VALUES (?,?)", post, user); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, "DELETE FROM mate_favorites WHERE mate_post_id=? AND user_id=?", post, user); err != nil {
				return err
			}
		}
		return tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM mate_favorites WHERE mate_post_id=?", post).Scan(&count)
	})
	return
}

func (r *Repository) FavoriteMates(ctx context.Context, userID int64) ([]model.Mate, error) {
	rows, err := r.db.QueryContext(ctx, mateSelect+"JOIN mate_favorites mf_filter ON mf_filter.mate_post_id=p.id WHERE mf_filter.user_id=? AND p.status='published' AND u.status='active' AND "+allowed("?", "p.author_id", true)+" ORDER BY mf_filter.created_at DESC, p.id DESC", userID, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Mate{}
	for rows.Next() {
		p, err := scanMate(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) Application(ctx context.Context, id int64) (model.Application, error) {
	var a model.Application
	err := r.db.QueryRowContext(ctx, `SELECT a.id,a.mate_post_id,a.applicant_id,a.status,p.author_id FROM applications a JOIN mate_posts p ON p.id=a.mate_post_id WHERE a.id=? AND `+allowed("p.author_id", "a.applicant_id", false), id).Scan(&a.ID, &a.MateID, &a.ApplicantID, &a.Status, &a.OwnerID)
	return a, err
}

func (r *Repository) Applications(ctx context.Context, post int64) ([]model.Application, error) {
	items := []model.Application{}
	rows, err := r.db.QueryContext(ctx, `SELECT a.id,a.message,a.status,a.created_at,a.responded_at,c.id,u.id,u.username,u.nickname,u.avatar,u.bio FROM applications a JOIN users u ON u.id=a.applicant_id LEFT JOIN conversations c ON c.application_id=a.id JOIN mate_posts p ON p.id=a.mate_post_id WHERE a.mate_post_id=? AND `+allowed("p.author_id", "a.applicant_id", false)+` ORDER BY CASE a.status WHEN 'pending' THEN 0 ELSE 1 END,a.created_at DESC,a.id DESC`, post)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var a model.Application
		var created time.Time
		var responded sql.NullTime
		var conversation sql.NullInt64
		var avatar sql.NullString
		if err := rows.Scan(&a.ID, &a.Message, &a.Status, &created, &responded, &conversation, &a.Applicant.ID, &a.Applicant.Username, &a.Applicant.Nickname, &avatar, &a.Applicant.Bio); err != nil {
			return nil, err
		}
		a.CreatedAt = timestamp(created)
		a.RespondedAt = optionalTime(responded)
		if conversation.Valid {
			a.ConversationID = &conversation.Int64
		}
		a.Applicant.Avatar = optionalString(avatar)
		items = append(items, a)
	}
	return items, rows.Err()
}

func (r *Repository) MyApplications(ctx context.Context, user int64, received bool) ([]model.MyApplication, error) {
	condition := "a.applicant_id=?"
	if received {
		condition = "p.author_id=?"
	}
	rows, err := r.db.QueryContext(ctx, `SELECT a.id,a.message,a.status,a.created_at,p.id,p.title,p.status,requester.nickname,owner.nickname,c.id FROM applications a JOIN mate_posts p ON p.id=a.mate_post_id JOIN users requester ON requester.id=a.applicant_id JOIN users owner ON owner.id=p.author_id LEFT JOIN conversations c ON c.application_id=a.id WHERE `+condition+" AND "+allowed("p.author_id", "a.applicant_id", false)+" ORDER BY a.created_at DESC,a.id DESC", user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.MyApplication{}
	for rows.Next() {
		var a model.MyApplication
		var created time.Time
		var conversation sql.NullInt64
		if err := rows.Scan(&a.ID, &a.Message, &a.Status, &created, &a.Post.ID, &a.Post.Title, &a.Post.Status, &a.ApplicantNickname, &a.OwnerNickname, &conversation); err != nil {
			return nil, err
		}
		a.CreatedAt = timestamp(created)
		if conversation.Valid {
			a.ConversationID = &conversation.Int64
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

var ErrFull = errors.New("mate post is full")

func (r *Repository) RespondApplication(ctx context.Context, a model.Application, accept bool) (conversation *int64, err error) {
	err = r.transaction(ctx, func(tx *sql.Tx) error {
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM applications WHERE id=? FOR UPDATE", a.ID).Scan(&status); err != nil {
			return err
		}
		if status != "pending" {
			return ErrProcessed
		}
		if accept {
			var capacity, accepted int
			if err := tx.QueryRowContext(ctx, "SELECT capacity, (SELECT COUNT(*) FROM applications WHERE mate_post_id=? AND status='accepted') FROM mate_posts WHERE id=? FOR UPDATE", a.MateID, a.MateID).Scan(&capacity, &accepted); err != nil {
				return err
			}
			if accepted >= capacity {
				return ErrFull
			}
		}
		next := "rejected"
		if accept {
			next = "accepted"
		}
		if _, err := tx.ExecContext(ctx, "UPDATE applications SET status=?,responded_at=CURRENT_TIMESTAMP(3) WHERE id=?", next, a.ID); err != nil {
			return err
		}
		if accept {
			var existingConvID int64
			err := tx.QueryRowContext(ctx, "SELECT id FROM conversations WHERE application_id=?", a.ID).Scan(&existingConvID)
			if err == nil {
				conversation = &existingConvID
			} else if errors.Is(err, sql.ErrNoRows) {
				result, err := tx.ExecContext(ctx, "INSERT INTO conversations(application_id,user_a_id,user_b_id) VALUES (?,?,?)", a.ID, a.OwnerID, a.ApplicantID)
				if err != nil {
					return err
				}
				id, err := result.LastInsertId()
				if err != nil {
					return err
				}
				conversation = &id
			} else {
				return err
			}
		}
		return nil
	})
	return
}
