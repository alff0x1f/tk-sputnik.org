package wordpress

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// attachment is a file that the old site knew.
type attachment struct {
	ID, Parent int64
	// File is the path in the uploads directory.
	File    string
	Caption string
	Alt     string
}

var (
	galleryCode   = regexp.MustCompile(`\[gallery\b([^\]]*)\]`)
	fileCode      = regexp.MustCompile(`\[(?:map|gview)\b([^\]]*)\]`)
	codeAttribute = regexp.MustCompile(`([a-z]+)\s*=\s*["“”″']([^"“”″']*)["“”″']`)
)

func codeAttributes(source string) map[string]string {
	attributes := map[string]string{}
	matches := codeAttribute.FindAllStringSubmatch(source, -1)
	if matches == nil {
		// The editor escaped the quotes of some shortcodes.
		matches = codeAttribute.FindAllStringSubmatch(html.UnescapeString(source), -1)
	}
	for _, match := range matches {
		attributes[match[1]] = strings.TrimSpace(html.UnescapeString(match[2]))
	}
	return attributes
}

// attachments has the files of the galleries and the covers. Its slices have the order of the galleries.
type attachments struct {
	byID     map[int64]attachment
	byParent map[int64][]attachment
}

func readAttachments(ctx context.Context, db querier, schema string) (attachments, error) {
	found := attachments{map[int64]attachment{}, map[int64][]attachment{}}
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT p.id, p.post_parent, f.meta_value, p.post_excerpt, coalesce(a.meta_value, '')
		FROM %[1]s.posts p JOIN %[1]s.postmeta f ON f.post_id = p.id AND f.meta_key = '_wp_attached_file'
		LEFT JOIN %[1]s.postmeta a ON a.post_id = p.id AND a.meta_key = '_wp_attachment_image_alt'
		WHERE p.post_type = 'attachment' ORDER BY p.menu_order, p.id`, pgx.Identifier{schema}.Sanitize()))
	if err != nil {
		return found, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[attachment])
	for _, a := range list {
		found.byID[a.ID] = a
		found.byParent[a.Parent] = append(found.byParent[a.Parent], a)
	}
	return found, err
}

// gallery returns the images of a gallery. Without a list of IDs, it has all images of its post.
func (a attachments) gallery(postID int64, attributes map[string]string) []attachment {
	var images []attachment
	for _, id := range parseIDs(attributes["ids"]) {
		if image, ok := a.byID[id]; ok {
			images = append(images, image)
		}
	}
	if attributes["ids"] == "" {
		excluded := parseIDs(attributes["exclude"])
		for _, image := range a.byParent[postID] {
			if !slices.Contains(excluded, image.ID) {
				images = append(images, image)
			}
		}
	}
	return slices.DeleteFunc(images, func(image attachment) bool { return !hasType(image.File, imageTypes) })
}

func parseIDs(list string) []int64 {
	var ids []int64
	for part := range strings.SplitSeq(list, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// addressesOf returns the images and the documents of a text.
func addressesOf(postID int64, text string, files attachments) []string {
	var found []string
	add := func(address string) {
		if address != "" {
			found = append(found, address)
		}
	}
	link := ""
	tokens := html.NewTokenizer(strings.NewReader(text))
	for tokens.Next() != html.ErrorToken {
		token := tokens.Token()
		switch {
		case token.Type == html.TextToken:
			for _, match := range galleryCode.FindAllStringSubmatch(token.Data, -1) {
				for _, image := range files.gallery(postID, codeAttributes(match[1])) {
					add(uploads + image.File)
				}
			}
			for _, match := range fileCode.FindAllStringSubmatch(token.Data, -1) {
				for _, value := range codeAttributes(match[1]) {
					add(linkedFile(value))
				}
			}
		case token.DataAtom == atom.A && token.Type == html.EndTagToken:
			link = ""
		case token.DataAtom == atom.A:
			link = attributeOf(token.Attr, "href")
			add(linkedFile(link))
		case token.DataAtom == atom.Img:
			address, _ := photoAddress(attributeOf(token.Attr, "src"), link)
			add(address)
		}
	}
	return found
}

func attributeOf(attributes []html.Attribute, name string) string {
	for _, a := range attributes {
		if a.Key == name {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}
