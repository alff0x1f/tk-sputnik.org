package phpbb

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Values of phpBB.
const (
	forumWithTopics = 1
	guestID         = 1
	statusClosed    = 1
	statusMoved     = 2
)

type forum struct {
	id                int64
	name, description string
}

type oldTopic struct {
	id, forumID    int64
	title          string
	pinned, closed bool
	poll           bool
	// posts are the IDs of the imported posts.
	posts []int64
}

type oldPost struct {
	id, topicID int64
	// authorID is nil for a guest.
	authorID  *int64
	guestName *string
	createdAt time.Time
	text      Text
}

type oldUser struct {
	id           int64
	name         string
	email        *string
	registeredAt time.Time
	// avatar is empty if the user has an avatar, but its file is lost.
	avatar    []byte
	hasAvatar bool
}

// forumData is the part of the raw copy that the importer uses.
type forumData struct {
	forums []forum
	topics map[int64]*oldTopic
	posts  []oldPost
	users  []oldUser
	// moved has the new IDs of the moved topics.
	moved                              map[int64]int64
	maxForum, maxTopic, maxPost, maxID int64
}

// reader reads the raw copy. The schema is already quoted.
type reader struct {
	tx     pgx.Tx
	schema string
}

func read(ctx context.Context, tx pgx.Tx, schema string, report *Report) (*forumData, error) {
	r := reader{tx, pgx.Identifier{schema}.Sanitize()}
	data := &forumData{topics: map[int64]*oldTopic{}, moved: map[int64]int64{}}
	err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT (SELECT max(forum_id) FROM %[1]s.forums), (SELECT max(topic_id) FROM %[1]s.topics),
		(SELECT max(post_id) FROM %[1]s.posts), (SELECT max(user_id) FROM %[1]s.users)`, r.schema)).
		Scan(&data.maxForum, &data.maxTopic, &data.maxPost, &data.maxID)
	if err != nil {
		return nil, fmt.Errorf("read the largest IDs: %w", err)
	}
	for _, step := range []struct {
		name string
		read func(context.Context, *forumData, *Report) error
	}{{"forums", r.forums}, {"topics", r.topics}, {"posts", r.posts}, {"attachments", r.attachments}, {"users", r.users}} {
		if err := step.read(ctx, data, report); err != nil {
			return nil, fmt.Errorf("read %s: %w", step.name, err)
		}
	}
	data.dropEmptyTopics(report)
	return data, nil
}

func (r reader) forums(ctx context.Context, data *forumData, _ *Report) error {
	rows, err := r.tx.Query(ctx, "SELECT forum_id, forum_name, forum_desc FROM "+r.schema+".forums WHERE forum_type = $1 ORDER BY left_id", forumWithTopics)
	if err != nil {
		return err
	}
	var f forum
	_, err = pgx.ForEachRow(rows, []any{&f.id, &f.name, &f.description}, func() error {
		data.forums = append(data.forums, forum{f.id, html.UnescapeString(f.name), html.UnescapeString(f.description)})
		return nil
	})
	return err
}

func (r reader) topics(ctx context.Context, data *forumData, report *Report) error {
	rows, err := r.tx.Query(ctx, `SELECT topic_id, forum_id, topic_title, topic_type IN (1, 2), topic_status, topic_approved = 1,
		poll_start > 0, topic_moved_id FROM `+r.schema+".topics ORDER BY topic_id")
	if err != nil {
		return err
	}
	var t oldTopic
	var status, movedID int64
	var approved bool
	_, err = pgx.ForEachRow(rows, []any{&t.id, &t.forumID, &t.title, &t.pinned, &status, &approved, &t.poll, &movedID}, func() error {
		switch {
		case status == statusMoved:
			data.moved[t.id] = movedID
			report.skipTopic(skipMoved, t.id)
		case !approved:
			report.skipTopic(skipUnapproved, t.id)
		default:
			topic := t
			topic.title, topic.closed = html.UnescapeString(t.title), status == statusClosed
			data.topics[t.id] = &topic
		}
		return nil
	})
	return err
}

func (r reader) posts(ctx context.Context, data *forumData, report *Report) error {
	rows, err := r.tx.Query(ctx, fmt.Sprintf(`SELECT p.post_id, p.topic_id, CASE WHEN p.poster_id <> $1 THEN u.user_id END, p.post_username,
			p.post_time, p.post_approved = 1, p.post_text, p.bbcode_uid
		FROM %[1]s.posts p
		LEFT JOIN %[1]s.users u ON u.user_id = p.poster_id
		ORDER BY p.post_id`, r.schema), guestID)
	if err != nil {
		return err
	}
	var p oldPost
	var name string
	var seconds int64
	var approved bool
	_, err = pgx.ForEachRow(rows, []any{&p.id, &p.topicID, &p.authorID, &name, &seconds, &approved, &p.text.Source, &p.text.UID}, func() error {
		topic := data.topics[p.topicID]
		switch {
		case !approved:
			report.skipPost(skipUnapproved, p.id)
			return nil
		case topic == nil:
			report.skipPost(skipLostTopic, p.id)
			return nil
		}
		post := p
		post.createdAt = time.Unix(seconds, 0)
		if p.authorID == nil {
			guest := html.UnescapeString(name)
			post.guestName = &guest
		}
		topic.posts = append(topic.posts, p.id)
		data.posts = append(data.posts, post)
		// The next row must not write into the memory of this post.
		p.authorID = nil
		return nil
	})
	return err
}

// attachments reads only the files of the imported posts.
func (r reader) attachments(ctx context.Context, data *forumData, _ *Report) error {
	posts := make(map[int64]*oldPost, len(data.posts))
	for i := range data.posts {
		posts[data.posts[i].id] = &data.posts[i]
	}
	rows, err := r.tx.Query(ctx, `SELECT post_msg_id, real_filename, attach_comment, physical_filename, lower(extension)
		FROM `+r.schema+".attachments WHERE in_message = 0 AND is_orphan = 0 ORDER BY attach_id DESC")
	if err != nil {
		return err
	}
	var postID int64
	var a Attachment
	_, err = pgx.ForEachRow(rows, []any{&postID, &a.Name, &a.Comment, &a.file, &a.extension}, func() error {
		p := posts[postID]
		if p == nil {
			return nil
		}
		attachment := a
		attachment.Name = strings.TrimSpace(html.UnescapeString(a.Name))
		// In some comments, the entities are escaped one more time.
		comment := html.UnescapeString(html.UnescapeString(a.Comment))
		attachment.Comment = strings.TrimSpace(strings.ReplaceAll(comment, "\r\n", "\n"))
		p.text.Attachments = append(p.text.Attachments, attachment)
		return nil
	})
	return err
}

// users reads only the authors of the imported posts.
func (r reader) users(ctx context.Context, data *forumData, _ *Report) error {
	authors := map[int64]bool{}
	for _, p := range data.posts {
		if p.authorID != nil {
			authors[*p.authorID] = true
		}
	}
	rows, err := r.tx.Query(ctx, fmt.Sprintf(`SELECT u.user_id, u.username, nullif(u.user_email, ''), u.user_regdate, u.user_avatar_type > 0, a.image
		FROM %[1]s.users u LEFT JOIN %[1]s.avatars a ON a.user_id = u.user_id ORDER BY u.user_id`, r.schema))
	if err != nil {
		return err
	}
	var u oldUser
	var seconds int64
	_, err = pgx.ForEachRow(rows, []any{&u.id, &u.name, &u.email, &seconds, &u.hasAvatar, &u.avatar}, func() error {
		if !authors[u.id] {
			return nil
		}
		user := oldUser{id: u.id, name: html.UnescapeString(u.name), registeredAt: time.Unix(seconds, 0), hasAvatar: u.hasAvatar, avatar: bytes.Clone(u.avatar)}
		if u.email != nil {
			email := html.UnescapeString(*u.email)
			user.email = &email
		}
		data.users = append(data.users, user)
		return nil
	})
	return err
}

func (d *forumData) dropEmptyTopics(report *Report) {
	for id, t := range d.topics {
		if len(t.posts) == 0 {
			report.skipTopic(skipEmpty, id)
			delete(d.topics, id)
		} else if t.poll {
			report.polls = append(report.polls, record{id, t.title})
		}
	}
	// A topic can move many times. The loop has a limit, because a broken source can have a circle.
	for id, next := range d.moved {
		for range len(d.moved) {
			if after, ok := d.moved[next]; ok {
				next = after
			}
		}
		if d.topics[next] == nil {
			delete(d.moved, id)
			report.lostMoves = append(report.lostMoves, id)
		} else {
			d.moved[id] = next
		}
	}
}

// resolve finds a target among the imported records. They keep their old IDs on this site.
func (d *forumData) resolve(channels map[int64]int64) func([]Target) (string, bool) {
	posts := make(map[int64]bool, len(d.posts))
	for _, p := range d.posts {
		posts[p.id] = true
	}
	return func(targets []Target) (string, bool) {
		for _, t := range targets {
			topicID := t.ID
			if next, ok := d.moved[topicID]; ok {
				topicID = next
			}
			topic := d.topics[topicID]
			switch {
			case t.Kind == TargetPost && posts[t.ID]:
				return fmt.Sprintf("/posts/%d/", t.ID), true
			case t.Kind == TargetStart && topic != nil && t.Start < len(topic.posts):
				return fmt.Sprintf("/posts/%d/", topic.posts[t.Start]), true
			case t.Kind == TargetTopic && topic != nil:
				return fmt.Sprintf("/topics/%d/", topicID), true
			case t.Kind == TargetForum && channels[t.ID] != 0:
				return fmt.Sprintf("/channels/%d/", channels[t.ID]), true
			}
		}
		return "", false
	}
}
