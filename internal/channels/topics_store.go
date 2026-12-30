package channels

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// topicRow is a topic in a list. The fields have the order of the columns in selectTopics.
type topicRow struct {
	ID             int64
	Title          string
	Kind           string
	Pinned, Closed bool
	Author         string
	AuthorAvatar   string
	CreatedAt      time.Time
	LastAuthor     string
	LastAvatar     string
	LastExcerpt    string
	LastAt         time.Time
	Comments       int
	ChannelID      int64
	ChannelName    string
}

// topicCounts has the fields in the order of the columns in countVisibleTopics.
type topicCounts struct {
	All, Unanswered int
}

// topic has the fields in the order of the columns in findTopic.
type topic struct {
	ID          int64
	Title       string
	Closed      bool
	ChannelID   int64
	ChannelName string
	LastPostID  int64
	Comments    int
}

// post has the fields in the order of the columns in listPosts.
type post struct {
	ID        int64
	Author    string
	Avatar    string
	HTML      string
	CreatedAt time.Time
}

// postAuthor is the name of the author of the post p. The user u can be missing.
const postAuthor = "coalesce(u.username, nullif(p.guest_name, ''), 'Гость')"

// The queries by the ID of a channel or a topic do not check the access. Use findChannel or findTopic before them.

func countTopics(ctx context.Context, db DB, channelID int64) (int, error) {
	rows, err := db.Query(ctx, "SELECT count(*) FROM topics WHERE channel_id = $1 AND last_post_id IS NOT NULL", channelID)
	if err != nil {
		return 0, fmt.Errorf("count topics: %w", err)
	}
	count, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[int])
	if err != nil {
		return 0, fmt.Errorf("read the count of topics: %w", err)
	}
	return count, nil
}

const (
	newestFirst = "t.last_post_at DESC, t.last_post_id DESC"
	hasOnePost  = "NOT EXISTS (SELECT FROM posts WHERE topic_id = t.id AND id < t.last_post_id)"
)

func listTopics(ctx context.Context, db DB, channelID int64, page int) ([]topicRow, error) {
	return selectTopics(ctx, db, "t.channel_id = $1", "t.pinned DESC, "+newestFirst, channelID, page)
}

// selectTopics returns one page of topics. The argument of the condition is $1.
// It reads the texts and the names only for the topics of the page. Without NOT MATERIALIZED, it reads all posts.
func selectTopics(ctx context.Context, db DB, condition, order string, arg int64, page int) ([]topicRow, error) {
	rows, err := db.Query(ctx, `WITH t AS (
			SELECT t.id, t.title, t.kind, t.pinned, t.closed, t.last_post_id, t.last_post_at, c.id AS channel_id, c.name AS channel_name
			FROM topics t JOIN channels c ON c.id = t.channel_id
			WHERE t.last_post_id IS NOT NULL AND `+condition+`
			ORDER BY `+order+` LIMIT $2 OFFSET $3
		), names AS NOT MATERIALIZED (
			SELECT p.id, p.created_at, p.excerpt, `+postAuthor+` AS author, coalesce(u.avatar, '') AS avatar FROM posts p LEFT JOIN users u ON u.id = p.author_id
		)
		SELECT t.id, t.title, t.kind, t.pinned, t.closed, leader.author, leader.avatar, leader.created_at, last.author, last.avatar, last.excerpt, t.last_post_at,
			(SELECT count(*) - 1 FROM posts WHERE topic_id = t.id), t.channel_id, t.channel_name
		FROM t
		JOIN names leader ON leader.id = (SELECT min(id) FROM posts WHERE topic_id = t.id)
		JOIN names last ON last.id = t.last_post_id
		ORDER BY `+order, arg, topicsOnPage, (page-1)*topicsOnPage)
	if err != nil {
		return nil, fmt.Errorf("select topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, pgx.RowToStructByPos[topicRow])
	if err != nil {
		return nil, fmt.Errorf("read topics: %w", err)
	}
	return topics, nil
}

// countVisibleTopics counts the topics of all channels that the person can see.
func countVisibleTopics(ctx context.Context, db DB, userID int64) (topicCounts, error) {
	rows, err := db.Query(ctx, "SELECT count(*), count(*) FILTER (WHERE "+hasOnePost+`)
		FROM topics t JOIN channels c ON c.id = t.channel_id WHERE t.last_post_id IS NOT NULL AND `+visible, userID)
	if err != nil {
		return topicCounts{}, fmt.Errorf("count visible topics: %w", err)
	}
	counts, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[topicCounts])
	if err != nil {
		return topicCounts{}, fmt.Errorf("read the counts of visible topics: %w", err)
	}
	return counts, nil
}

// listVisibleTopics returns the topics of all channels that the person can see. Pinned topics have no special place.
func listVisibleTopics(ctx context.Context, db DB, userID int64, onlyUnanswered bool, page int) ([]topicRow, error) {
	condition := visible
	if onlyUnanswered {
		condition += " AND " + hasOnePost
	}
	return selectTopics(ctx, db, condition, newestFirst, userID, page)
}

// findTopic returns pgx.ErrNoRows if the person cannot see the topic.
func findTopic(ctx context.Context, db DB, userID, id int64) (topic, error) {
	rows, err := db.Query(ctx, `SELECT t.id, t.title, t.closed, c.id, c.name, p.last_id, p.comments
		FROM topics t JOIN channels c ON c.id = t.channel_id
		JOIN LATERAL (
			SELECT max(id) AS last_id, count(*) - 1 AS comments FROM posts WHERE topic_id = t.id HAVING count(*) > 0
		) p ON true
		WHERE `+visible+" AND t.id = $2", userID, id)
	if err != nil {
		return topic{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[topic])
}

// findPost returns the topic of the post and the count of the posts before it.
// The error is pgx.ErrNoRows if the person cannot see the post.
func findPost(ctx context.Context, db DB, userID, id int64) (topicID int64, position int, err error) {
	rows, err := db.Query(ctx, `SELECT t.id, (SELECT count(*) FROM posts WHERE topic_id = t.id AND id < p.id)
		FROM posts p JOIN topics t ON t.id = p.topic_id JOIN channels c ON c.id = t.channel_id
		WHERE `+visible+" AND p.id = $2", userID, id)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	if !rows.Next() {
		if rows.Err() != nil {
			return 0, 0, rows.Err()
		}
		return 0, 0, pgx.ErrNoRows
	}
	err = rows.Scan(&topicID, &position)
	return topicID, position, err
}

// listPosts returns the leader and the comments of one page. The first argument is the position of the first comment.
func listPosts(ctx context.Context, db DB, topicID int64, first int) ([]post, error) {
	const selectPosts = `SELECT p.id, ` + postAuthor + `, coalesce(u.avatar, ''), p.html, p.created_at
		FROM posts p LEFT JOIN users u ON u.id = p.author_id WHERE p.topic_id = $1 ORDER BY p.id`
	rows, err := db.Query(ctx, "("+selectPosts+" LIMIT 1) UNION ALL ("+selectPosts+" LIMIT $2 OFFSET $3) ORDER BY 1",
		topicID, commentsOnPage, first)
	if err != nil {
		return nil, fmt.Errorf("select posts: %w", err)
	}
	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[post])
	if err != nil {
		return nil, fmt.Errorf("read posts: %w", err)
	}
	return posts, nil
}
