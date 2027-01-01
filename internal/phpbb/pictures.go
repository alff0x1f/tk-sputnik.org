package phpbb

import (
	"html"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	yandexPictures = "img-fotki.yandex.ru"
	// mobilePath is the end of the address of the icon that the old forum added to each post from a phone.
	mobilePath = "/images/mobile.png"
)

var (
	// pictureHosts show a picture on a page of their own. The page has nothing else for the reader.
	pictureHosts = []string{"fotki.yandex.ru", yandexPictures, "radikal.ru", "hostingkartinok.com", "savepic.ru", "savepic.su",
		"ipicture.ru", "fastpic.ru", "imageshost.ru", "imageshack.us", "imagehost.org"}
	yandexSize  = regexp.MustCompile(`_(?:X{0,3}[SL]|M)(?:\.[a-z]+)?$`)
	radikalPage = regexp.MustCompile(`(?i)^/F/([^/]+/.+\.(?:jpe?g|png|gif))(?:\.html)?$`)
)

// findPictures gives each picture its addresses. It removes the links that only open the same picture, so the download
// and the import see the same tree.
func findPictures(root *node) {
	var children []*node
	for _, n := range root.children {
		switch n.tag {
		case "img":
			preparePicture(n)
		case "url":
			// The text of a link without children is its address.
			findPictures(n)
			if link := strings.TrimSpace(n.option); schemePattern.MatchString(link) && opensPicture(n, link) {
				children = append(children, n.children...)
				continue
			}
		default:
			findPictures(n)
		}
		children = append(children, n)
	}
	root.children = children
}

func preparePicture(n *node) {
	address := strings.TrimSpace(n.text)
	switch u, err := url.Parse(address); {
	case !schemePattern.MatchString(address):
		n.tag = tagText
	case err == nil && strings.HasSuffix(u.Path, mobilePath):
		n.tag, n.text = tagMobile, ""
	default:
		n.text, n.addresses = address, withOriginal(address)
	}
}

// opensPicture is true if a link goes to a picture file or to a page of a picture host. A file is the full size of the
// picture only if the link has no other pictures.
func opensPicture(n *node, link string) bool {
	pictures := picturesIn(n)
	if len(pictures) == 0 {
		return false
	}
	file, isFile := pictureFile(link)
	if len(pictures) == 1 {
		if only := pictures[0]; isFile || isSamePicture(link, only.text) {
			only.addresses = unique(append(withOriginal(file), only.addresses...))
			return true
		}
	}
	return !isFile && isOn(link, pictureHosts)
}

func picturesIn(n *node) []*node {
	if n.tag == "img" {
		return []*node{n}
	}
	var pictures []*node
	for _, child := range n.children {
		pictures = append(pictures, picturesIn(child)...)
	}
	return pictures
}

// pictureFile returns the address of the picture that a link means.
func pictureFile(link string) (address string, ok bool) {
	u, err := url.Parse(link)
	if err != nil {
		return link, false
	}
	if isOn(link, []string{"radikal.ru"}) {
		if match := radikalPage.FindStringSubmatch(u.EscapedPath()); match != nil {
			return "http://" + match[1], true
		}
	}
	extension := strings.TrimPrefix(strings.ToLower(path.Ext(u.Path)), ".")
	return link, slices.Contains(photoExtensions, extension)
}

func isSamePicture(link, address string) bool {
	if link == address {
		return true
	}
	id, ok := forumFile(link)
	other, otherOK := forumFile(address)
	return ok && otherOK && id == other
}

func isOn(address string, hosts []string) bool {
	host := domainOf(address)
	return slices.ContainsFunc(hosts, func(h string) bool { return host == h || strings.HasSuffix(host, "."+h) })
}

func domainOf(address string) string { return strings.ToLower(serverName(address)) }

// withOriginal puts the full size of a Yandex picture before the smaller one.
func withOriginal(address string) []string {
	u, err := url.Parse(address)
	if err != nil || domainOf(address) != yandexPictures || !yandexSize.MatchString(u.Path) {
		return []string{address}
	}
	original := *u
	original.Path, original.RawPath = yandexSize.ReplaceAllString(u.Path, "_orig"), ""
	return []string{original.String(), address}
}

func unique(addresses []string) []string {
	var result []string
	for _, address := range addresses {
		if !slices.Contains(result, address) {
			result = append(result, address)
		}
	}
	return result
}

// forumFile returns the ID of the attachment for the address of a file on the old forum.
func forumFile(address string) (id int64, ok bool) {
	u, isOld := oldPage(address)
	if !isOld || strings.TrimPrefix(u.Path, "/forum") != "/download/file.php" {
		return 0, false
	}
	id, err := strconv.ParseInt(leadingID.FindString(u.Query().Get("id")), 10, 64)
	return id, err == nil
}

// siteFile returns the path in the directory of the old site for the address of a picture. Its server does not have these
// files any more.
func siteFile(address string) (name string, ok bool) {
	u, err := url.Parse(address)
	if _, isPhoto := pictureFile(address); err != nil || !isPhoto {
		return "", false
	}
	name = strings.TrimPrefix(path.Clean("/"+u.Path), "/")
	switch strings.ToLower(u.Hostname()) {
	case "veloufa.ru", "www.veloufa.ru":
		return name, true
	case "static.veloufa.ru":
		return "wp-content/uploads/" + name, true
	}
	return "", false
}

const (
	pictureName = "Изображение"
	// maxInlineHeight is for smileys, counters and small banners.
	maxInlineHeight = 64
)

func isInline(a Attachment) bool { return a.Preview.Height <= maxInlineHeight }

// copyOf returns our copy of a picture from the best address. Without a copy, the result is empty.
func (c *converter) copyOf(n *node) Attachment {
	for _, address := range n.addresses {
		if a, ok := c.pictures[address]; ok {
			return a
		}
	}
	return Attachment{}
}

func (c *converter) isLost(n *node) bool { return !c.copyOf(n).isPhoto() }

func (c *converter) picture(n *node, inLink bool) string {
	switch a := c.copyOf(n); {
	case !a.isPhoto() && inLink:
		// The link has the text of its lost pictures before it.
		return ""
	case !a.isPhoto():
		c.problems.Pictures = append(c.problems.Pictures, n.text)
		return attachmentSpan(html.EscapeString(pictureName + " не сохранилось (" + serverName(n.text) + ")"))
	case isInline(a):
		return a.image()
	default:
		return a.figure(inLink)
	}
}

// lostPictures returns the texts of the pictures without a copy, each with a space after it.
func (c *converter) lostPictures(n *node) string {
	var b strings.Builder
	for _, p := range picturesIn(n) {
		if c.isLost(p) {
			b.WriteString(c.picture(p, false) + " ")
		}
	}
	return b.String()
}
