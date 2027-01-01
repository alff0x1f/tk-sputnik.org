package phpbb

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// TargetKind tells how to find the object of an old address.
type TargetKind int

const (
	// TargetPost has the old ID of a post.
	TargetPost TargetKind = iota
	// TargetStart has the old ID of a topic and the count of the posts before the necessary one.
	TargetStart
	// TargetTopic has the old ID of a topic.
	TargetTopic
	// TargetForum has the old ID of a forum.
	TargetForum
)

type Target struct {
	Kind  TargetKind
	ID    int64
	Start int
}

const (
	topicPage = "viewtopic.php"
	forumPage = "viewforum.php"
)

var (
	oldHosts     = []string{"veloufa.ru", "www.veloufa.ru", "forum.veloufa.ru"}
	postFragment = regexp.MustCompile(`^p(\d+)$`)
	leadingID    = regexp.MustCompile(`^\d+`)
)

// ParseAddress returns the possible targets of a link to the old forum. For all other links, internal is false.
func ParseAddress(address string) (targets []Target, internal bool) {
	u, ok := oldPage(address)
	if !ok {
		return nil, false
	}
	page := strings.TrimPrefix(strings.TrimPrefix(u.Path, "/forum"), "/")
	if page != topicPage && page != forumPage {
		return nil, false
	}
	return Targets(page == topicPage, u.Query(), u.Fragment), true
}

// oldPage is ok for an address on a server of the old forum.
func oldPage(address string) (u *url.URL, ok bool) {
	// Some people copied an address from the source of a page.
	u, err := url.Parse(strings.ReplaceAll(address, "&amp;", "&"))
	return u, err == nil && (u.Scheme == "http" || u.Scheme == "https") && slices.Contains(oldHosts, strings.ToLower(u.Hostname()))
}

// Targets returns the possible targets, the most exact one first. The first that exists is the correct one.
func Targets(topic bool, query url.Values, fragment string) []Target {
	var targets []Target
	add := func(kind TargetKind, value string, start int) {
		if id, err := strconv.ParseInt(leadingID.FindString(value), 10, 64); err == nil {
			targets = append(targets, Target{kind, id, start})
		}
	}
	if topic {
		if match := postFragment.FindStringSubmatch(fragment); match != nil {
			add(TargetPost, match[1], 0)
		}
		add(TargetPost, query.Get("p"), 0)
		if start, err := strconv.Atoi(leadingID.FindString(query.Get("start"))); err == nil {
			add(TargetStart, query.Get("t"), start)
		}
		add(TargetTopic, query.Get("t"), 0)
	}
	add(TargetForum, query.Get("f"), 0)
	return targets
}
