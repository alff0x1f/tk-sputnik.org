package channels

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var (
	errClosed      = errors.New("the topic is closed")
	errArchived    = errors.New("the topic is in the archive")
	errDeleted     = errors.New("the topic is deleted")
	errWrongParent = errors.New("the answered comment is not correct")
	errUsedKey     = errors.New("the key is from a different message")
)

// newPost is a message that is not in the database yet.
type newPost struct {
	authorID                int64
	source, html, excerpt   string
	sendKey                 string
	topicID                 int64
	parentID, answeredReply *int64
	photos                  []photo
}

// createComment also saves the photos. It returns the ID of the first copy if the same message came before, in a deleted
// topic too.
// The error is pgx.ErrNoRows if the person cannot see the topic.
func createComment(ctx context.Context, db DB, photosDir string, p newPost) (id int64, err error) {
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// The lock gives the IDs in the order of the commits, and no action can change the topic before the end.
		var closed, archived, deleted, admin bool
		if err := tx.QueryRow(ctx, `SELECT t.closed, t.archived_at IS NOT NULL, t.deleted_at IS NOT NULL, `+isAdmin+` FROM topics t JOIN channels c ON c.id = t.channel_id
			WHERE `+visible+" AND t.id = $2 FOR NO KEY UPDATE OF t", p.authorID, p.topicID).Scan(&closed, &archived, &deleted, &admin); err != nil {
			return err
		}
		var topicID int64
		id, topicID, err = findSent(ctx, tx, p)
		if err == nil && topicID != p.topicID {
			if deleted && !admin {
				return pgx.ErrNoRows
			}
			return errUsedKey
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		switch {
		case deleted && !admin:
			return pgx.ErrNoRows
		case deleted:
			return errDeleted
		case archived:
			return errArchived
		case closed:
			return errClosed
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT
			($2::bigint IS NULL OR EXISTS (SELECT FROM posts WHERE topic_id = $1 AND id = $2 AND parent_id IS NULL
				AND id > (SELECT min(id) FROM posts WHERE topic_id = $1)))
			AND ($3::bigint IS NULL OR EXISTS (SELECT FROM posts WHERE topic_id = $1 AND id = $3 AND parent_id = $2))`,
			p.topicID, p.parentID, p.answeredReply).Scan(&ok); err != nil {
			return fmt.Errorf("check the parent: %w", err)
		}
		if !ok {
			return errWrongParent
		}
		if id, err = insertPost(ctx, tx, p); err != nil {
			return err
		}
		return savePhotos(photosDir, p.photos)
	})
	return id, err
}

// createTopic also saves the photos. It returns the ID of the topic, or of its first copy if the same topic came before.
// The error is pgx.ErrNoRows if the person cannot see the channel.
func createTopic(ctx context.Context, db DB, photosDir string, channelID int64, title string, p newPost) (id int64, err error) {
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := findChannel(ctx, tx, p.authorID, channelID); err != nil {
			return err
		}
		// Without the lock, the same request at the same moment fails on the key.
		if _, err := tx.Exec(ctx, "SELECT FROM users WHERE id = $1 FOR NO KEY UPDATE", p.authorID); err != nil {
			return fmt.Errorf("lock the author: %w", err)
		}
		if _, id, err = findSent(ctx, tx, p); !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := tx.QueryRow(ctx, "INSERT INTO topics (channel_id, title) VALUES ($1, $2) RETURNING id", channelID, title).Scan(&id); err != nil {
			return fmt.Errorf("insert topic: %w", err)
		}
		p.topicID = id
		postID, err := insertPost(ctx, tx, p)
		if err != nil {
			return err
		}
		if err := startVisit(ctx, tx, p.authorID, id, postID); err != nil {
			return err
		}
		return savePhotos(photosDir, p.photos)
	})
	return id, err
}

// findSent returns pgx.ErrNoRows if the message did not come before.
func findSent(ctx context.Context, tx pgx.Tx, p newPost) (id, topicID int64, err error) {
	err = tx.QueryRow(ctx, "SELECT id, topic_id FROM posts WHERE author_id = $1 AND send_key = $2", p.authorID, p.sendKey).Scan(&id, &topicID)
	return id, topicID, err
}

func insertPost(ctx context.Context, tx pgx.Tx, p newPost) (id int64, err error) {
	err = tx.QueryRow(ctx, `INSERT INTO posts (topic_id, author_id, html, source, excerpt, send_key, parent_id, reply_to_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		p.topicID, p.authorID, p.html, p.source, p.excerpt, p.sendKey, p.parentID, p.answeredReply).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert post: %w", err)
	}
	return id, nil
}

// readPosition does not check the access.
func readPosition(ctx context.Context, db DB, id int64) (int, error) {
	rows, err := db.Query(ctx, "SELECT "+postPosition+" FROM posts p WHERE p.id = $1", id)
	if err != nil {
		return 0, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowTo[int])
}

// readPost does not check the access.
func readPost(ctx context.Context, db DB, topicID, id int64) (post, error) {
	rows, err := db.Query(ctx, selectPosts+"p.id = $2", topicID, id)
	if err != nil {
		return post{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[post])
}
