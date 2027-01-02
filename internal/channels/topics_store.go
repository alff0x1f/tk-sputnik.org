package channels

import (
	"context"
	"fmt"
	"strconv"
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
	// Audience is only in the mode «Выбрать темы». It is not from the query.
	Audience string `db:"-"`
}

// topicCounts has the fields in the order of the columns in countTopics. Unanswered is a part of All.
type topicCounts struct {
	All, Unanswered, Archived int
}

// topic has the fields in the order of the columns in findTopic.
type topic struct {
	ID          int64
	Title       string
	Pinned      bool
	Closed      bool
	Archived    bool
	Deleted     bool
	ChannelID   int64
	ChannelName string
	// LastGroupID is the last first-level comment, or the leader of a topic without comments.
	LastGroupID int64
	LastPostID  int64
	// Comments includes the replies. Groups are only the first-level comments.
	Comments, Groups int
}

// post has the fields in the order of the columns in selectPosts.
type post struct {
	ID        int64
	Author    string
	Avatar    string
	HTML      string
	CreatedAt time.Time
	// IsImported is true for a post from an old site.
	IsImported bool
	// HasText is false for a comment that has only photos.
	HasText bool
	// ParentID is 0 for the leader and for a first-level comment.
	ParentID int64
	// ReplyToID is 0 if the reply answers the first-level comment.
	ReplyToID     int64
	ReplyToAuthor string
	// IsNew is not from the query.
	IsNew bool `db:"-"`
}

// postAuthor is the name of the author of the post p. The user u can be missing.
const postAuthor = "coalesce(u.username, nullif(p.guest_name, ''), 'Гость')"

// inChannel does not check the access, and the queries by the ID of a topic do not check it too. Use findChannel or
// findTopic before them.
const inChannel = "t.channel_id = $1"

const (
	pinnedFirst = "t.pinned DESC, " + newestFirst
	newestFirst = "t.last_post_at DESC, t.last_post_id DESC"
	hasOnePost  = "NOT EXISTS (SELECT FROM posts WHERE topic_id = t.id AND id < t.last_post_id)"
)

// countTopics counts the topics that agree with the condition. The argument of the condition is $1.
func countTopics(ctx context.Context, db DB, condition string, arg int64) (topicCounts, error) {
	rows, err := db.Query(ctx, "SELECT count(*) FILTER (WHERE "+inLists+"), count(*) FILTER (WHERE "+inLists+" AND "+hasOnePost+"), count(*) FILTER (WHERE "+inArchive+`)
		FROM topics t JOIN channels c ON c.id = t.channel_id WHERE `+condition, arg)
	if err != nil {
		return topicCounts{}, fmt.Errorf("count topics: %w", err)
	}
	counts, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[topicCounts])
	if err != nil {
		return topicCounts{}, fmt.Errorf("read the counts of topics: %w", err)
	}
	return counts, nil
}

// selectTopics returns one page of topics. The arguments are for the condition.
// It reads the texts and the names only for the topics of the page. Without NOT MATERIALIZED, it reads all posts.
func selectTopics(ctx context.Context, db DB, condition, order string, page, size int, args ...any) ([]topicRow, error) {
	rows, err := db.Query(ctx, `WITH t AS (
			SELECT t.id, t.title, t.kind, t.pinned AND t.archived_at IS NULL AS pinned, t.closed, t.last_post_id, t.last_post_at, c.id AS channel_id, c.name AS channel_name
			FROM topics t JOIN channels c ON c.id = t.channel_id
			WHERE `+condition+`
			ORDER BY `+order+` LIMIT `+strconv.Itoa(size)+` OFFSET `+strconv.Itoa((page-1)*size)+`
		), names AS NOT MATERIALIZED (
			SELECT p.id, p.created_at, p.excerpt, `+postAuthor+` AS author, coalesce(u.avatar, '') AS avatar FROM posts p LEFT JOIN users u ON u.id = p.author_id
		)
		SELECT t.id, t.title, t.kind, t.pinned, t.closed, leader.author, leader.avatar, leader.created_at, last.author, last.avatar, last.excerpt, t.last_post_at,
			(SELECT count(*) - 1 FROM posts WHERE topic_id = t.id), t.channel_id, t.channel_name
		FROM t
		JOIN names leader ON leader.id = (SELECT min(id) FROM posts WHERE topic_id = t.id)
		JOIN names last ON last.id = t.last_post_id
		ORDER BY `+order, args...)
	if err != nil {
		return nil, fmt.Errorf("select topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, pgx.RowToStructByPos[topicRow])
	if err != nil {
		return nil, fmt.Errorf("read topics: %w", err)
	}
	return topics, nil
}

// findTopic returns pgx.ErrNoRows if the person cannot see the topic.
func findTopic(ctx context.Context, db DB, userID, id int64) (topic, error) {
	rows, err := db.Query(ctx, `SELECT t.id, t.title, t.pinned, t.closed, t.archived_at IS NOT NULL, t.deleted_at IS NOT NULL, c.id, c.name, p.last_group, p.last_post, p.comments, p.groups
		FROM topics t JOIN channels c ON c.id = t.channel_id
		JOIN LATERAL (
			SELECT max(id) FILTER (WHERE parent_id IS NULL) AS last_group, max(id) AS last_post, count(*) - 1 AS comments,
				count(*) FILTER (WHERE parent_id IS NULL) - 1 AS groups
			FROM posts WHERE topic_id = t.id HAVING count(*) > 0
		) p ON true
		WHERE `+visibleTopic+" AND t.id = $2", userID, id)
	if err != nil {
		return topic{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[topic])
}

// postPosition is the count of the first-level comments up to the group of the post p. It is 0 for the leader.
const postPosition = `(SELECT count(*) - 1 FROM posts
	WHERE topic_id = p.topic_id AND parent_id IS NULL AND id <= coalesce(p.parent_id, p.id))`

// findPost returns the topic of the post and its postPosition.
// The error is pgx.ErrNoRows if the person cannot see the post.
func findPost(ctx context.Context, db DB, userID, id int64) (topicID int64, position int, err error) {
	rows, err := db.Query(ctx, `SELECT t.id, `+postPosition+`
		FROM posts p JOIN topics t ON t.id = p.topic_id JOIN channels c ON c.id = t.channel_id
		WHERE `+visibleTopic+" AND p.id = $2", userID, id)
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

const selectPosts = `SELECT p.id, ` + postAuthor + `, coalesce(u.avatar, ''), p.html, p.created_at, p.source IS NULL, coalesce(p.source, '') <> '',
		coalesce(p.parent_id, 0), coalesce(p.reply_to_id, 0), coalesce(answered.username, '')
	FROM posts p LEFT JOIN users u ON u.id = p.author_id
	LEFT JOIN posts r ON r.id = p.reply_to_id LEFT JOIN users answered ON answered.id = r.author_id
	WHERE p.topic_id = $1 AND `

// listPosts returns the leader and the groups of one page. The first argument is the position of the first group.
func listPosts(ctx context.Context, db DB, topicID int64, first int) ([]post, error) {
	rows, err := db.Query(ctx, `WITH page AS (
			(SELECT id FROM posts WHERE topic_id = $1 ORDER BY id LIMIT 1)
			UNION ALL
			(SELECT id FROM posts WHERE topic_id = $1 AND parent_id IS NULL ORDER BY id LIMIT $2 OFFSET $3)
		) `+selectPosts+`coalesce(p.parent_id, p.id) IN (SELECT id FROM page) ORDER BY coalesce(p.parent_id, p.id), p.id`,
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
