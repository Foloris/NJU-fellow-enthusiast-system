package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"campus-fellow/server/internal/model"
)

var exchangeSelect = `SELECT p.id,p.author_id,p.tags,p.title,p.content,p.image_url,p.status,p.created_at,p.updated_at,
 (SELECT COUNT(*) FROM likes l WHERE l.post_id=p.id),
 (SELECT COUNT(*) FROM favorites f WHERE f.post_id=p.id),
 (SELECT COUNT(*) FROM comments c WHERE c.post_id=p.id AND ` + allowed("?", "c.user_id", true) + `),
 EXISTS(SELECT 1 FROM likes l WHERE l.post_id=p.id AND l.user_id=?),
 EXISTS(SELECT 1 FROM favorites f WHERE f.post_id=p.id AND f.user_id=?),
 u.id,u.username,u.nickname,u.avatar FROM exchange_posts p JOIN users u ON u.id=p.author_id `

func scanExchange(row scanner) (model.Exchange, error) {
	var p model.Exchange
	var tags string
	var image, avatar sql.NullString
	var created, updated time.Time
	err := row.Scan(&p.ID, &p.AuthorID, &tags, &p.Title, &p.Content, &image, &p.Status, &created, &updated, &p.LikeCount, &p.FavoriteCount, &p.CommentCount, &p.Liked, &p.Favorited, &p.Author.ID, &p.Author.Username, &p.Author.Nickname, &avatar)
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
	p.Author.Avatar = optionalString(avatar)
	p.CreatedAt = timestamp(created)
	p.UpdatedAt = timestamp(updated)
	return p, err
}

func (r *Repository) Exchanges(ctx context.Context, viewer int64, f model.Filter) (model.Page[model.Exchange], error) {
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
	switch f.Media {
	case "photos":
		conditions = append(conditions, "COALESCE(TRIM(p.image_url),'')<>''")
	case "notes":
		conditions = append(conditions, "COALESCE(TRIM(p.image_url),'')=''")
	}
	if f.Query != "" {
		conditions = append(conditions, "(p.title LIKE ? OR p.content LIKE ?)")
		args = append(args, "%"+f.Query+"%", "%"+f.Query+"%")
	}

	match, matchArgs, order, rankArgs := tagSearch(f.Tags)
	if f.Recommended && viewer > 0 && len(f.Tags) == 0 {
		tags, err := r.Interests(ctx, viewer)
		if err != nil {
			return model.Page[model.Exchange]{}, err
		}
		_, _, order, rankArgs = tagSearch(tags)
	}
	if match != "" {
		conditions = append(conditions, match)
		args = append(args, matchArgs...)
	}
	where := "WHERE " + strings.Join(conditions, " AND ")
	page := model.Page[model.Exchange]{Items: []model.Exchange{}, Page: f.Page, PageSize: f.PageSize}
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM exchange_posts p JOIN users u ON u.id=p.author_id "+where, args...).Scan(&page.Total); err != nil {
		return page, err
	}
	params := append([]any{viewer, viewer, viewer, viewer}, args...)
	params = append(params, rankArgs...)
	params = append(params, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := r.db.QueryContext(ctx, exchangeSelect+where+" ORDER BY "+order+"p.created_at DESC,p.id DESC LIMIT ? OFFSET ?", params...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanExchange(rows)
		if err != nil {
			return page, err
		}
		page.Items = append(page.Items, p)
	}
	return page, rows.Err()
}

func (r *Repository) Exchange(ctx context.Context, id, viewer int64) (model.Exchange, error) {
	return scanExchange(r.db.QueryRowContext(ctx, exchangeSelect+" WHERE p.id=? AND "+allowed("?", "p.author_id", false), viewer, viewer, viewer, viewer, id, viewer, viewer))
}

func (r *Repository) FavoriteExchanges(ctx context.Context, userID int64) ([]model.Exchange, error) {
	rows, err := r.db.QueryContext(ctx, exchangeSelect+"JOIN favorites fav ON fav.post_id=p.id WHERE fav.user_id=? AND p.status='published' AND u.status='active' AND "+allowed("?", "p.author_id", true)+" ORDER BY fav.created_at DESC, p.id DESC", userID, userID, userID, userID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Exchange{}
	for rows.Next() {
		p, err := scanExchange(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}
func (r *Repository) CreateExchange(ctx context.Context, author int64, in model.ExchangeInput) (int64, error) {
	tags, err := json.Marshal(in.Tags)
	if err != nil {
		return 0, err
	}
	result, err := r.db.ExecContext(ctx, "INSERT INTO exchange_posts(author_id,tags,title,content,image_url) VALUES (?,?,?,?,?)", author, string(tags), in.Title, in.Content, in.ImageURL)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
func (r *Repository) UpdateExchange(ctx context.Context, id int64, in model.ExchangeInput) error {
	tags, err := json.Marshal(in.Tags)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, "UPDATE exchange_posts SET tags=?,title=?,content=?,image_url=?,updated_at=CURRENT_TIMESTAMP(3) WHERE id=?", string(tags), in.Title, in.Content, in.ImageURL, id)
	return err
}
func (r *Repository) DeleteExchange(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM exchange_posts WHERE id=?", id)
	return err
}

func (r *Repository) Comments(ctx context.Context, id, viewer int64) ([]model.Comment, error) {
	items := []model.Comment{}
	rows, err := r.db.QueryContext(ctx, `SELECT c.id,c.parent_id,(SELECT COUNT(*) FROM comment_likes l WHERE l.comment_id=c.id),EXISTS(SELECT 1 FROM comment_likes l WHERE l.comment_id=c.id AND l.user_id=?),c.content,c.created_at,u.id,u.username,u.nickname,u.avatar FROM comments c JOIN users u ON u.id=c.user_id WHERE c.post_id=? AND `+allowed("?", "c.user_id", true)+" ORDER BY c.id", viewer, id, viewer, viewer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c model.Comment
		var created time.Time
		var avatar sql.NullString
		if err := rows.Scan(&c.ID, &c.ParentID, &c.LikeCount, &c.Liked, &c.Content, &created, &c.Author.ID, &c.Author.Username, &c.Author.Nickname, &avatar); err != nil {
			return nil, err
		}
		c.CreatedAt = timestamp(created)
		c.Author.Avatar = optionalString(avatar)
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *Repository) CreateComment(ctx context.Context, post, user int64, content string, parent *int64) (id, recipient int64, err error) {
	err = r.transaction(ctx, func(tx *sql.Tx) error {
		if parent != nil {
			if err := tx.QueryRowContext(ctx, "SELECT c.user_id FROM comments c WHERE c.id=? AND c.post_id=? AND "+allowed("?", "c.user_id", true)+" FOR UPDATE", *parent, post, user, user).Scan(&recipient); err != nil {
				return err
			}
		}
		result, err := tx.ExecContext(ctx, "INSERT INTO comments(post_id,user_id,content,parent_id) VALUES (?,?,?,?)", post, user, content, parent)
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		return err
	})
	return
}

func (r *Repository) ToggleCommentLike(ctx context.Context, id, user int64) (active bool, count int, owner, post int64, err error) {
	err = r.transaction(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, "SELECT c.user_id,c.post_id FROM comments c JOIN exchange_posts p ON p.id=c.post_id WHERE c.id=? AND p.status='published' AND "+allowed("?", "p.author_id", false)+" AND "+allowed("?", "c.user_id", true)+" FOR UPDATE", id, user, user, user, user).Scan(&owner, &post); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM comment_likes WHERE comment_id=? AND user_id=?", id, user)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		active = n == 0
		if active {
			if _, err = tx.ExecContext(ctx, "INSERT INTO comment_likes(comment_id,user_id) VALUES (?,?)", id, user); err != nil {
				return err
			}
		}
		return tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM comment_likes WHERE comment_id=?", id).Scan(&count)
	})
	return
}
func (r *Repository) CommentOwner(ctx context.Context, id int64) (int64, error) {
	var owner int64
	err := r.db.QueryRowContext(ctx, "SELECT user_id FROM comments WHERE id=?", id).Scan(&owner)
	return owner, err
}
func (r *Repository) DeleteComment(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM comments WHERE id=?", id)
	return err
}

func (r *Repository) ToggleReaction(ctx context.Context, post, user int64, favorite bool) (active bool, count int, err error) {
	table := "likes"
	if favorite {
		table = "favorites"
	}
	err = r.transaction(ctx, func(tx *sql.Tx) error {
		// Serialize toggles on the post so concurrent clicks cannot race the unique key.
		var id int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM exchange_posts WHERE id=? AND status='published' AND "+allowed("?", "author_id", false)+" FOR UPDATE", post, user, user).Scan(&id); err != nil {
			return err
		}
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE post_id=? AND user_id=?", post, user).Scan(&exists); err != nil {
			return err
		}
		active = exists == 0
		if active {
			if _, err := tx.ExecContext(ctx, "INSERT INTO "+table+"(post_id,user_id) VALUES (?,?)", post, user); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE post_id=? AND user_id=?", post, user); err != nil {
				return err
			}
		}
		return tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE post_id=?", post).Scan(&count)
	})
	return
}
