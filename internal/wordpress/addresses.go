package wordpress

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// uploads starts the address of each file from the uploads directory. The old site gave these files on four hosts.
const uploads = "http://veloufa.ru/wp-content/uploads/"

var (
	oldHosts  = []string{"veloufa.ru", "www.veloufa.ru", "old.veloufa.ru", "static.veloufa.ru"}
	iconPaths = regexp.MustCompile(`^/(?:wp-includes/|(?:forum/)?images/smilies/)`)

	// Google has two forms of addresses: with four parts before the size, and with one long key.
	googlePhoto = regexp.MustCompile(`^https?://(lh\d+\.(?:ggpht|googleusercontent)\.com)/([^/?]+/[^/?]+/[^/?]+/[^/?]+)/(?:[^/?]+/)?([^/?]+)`)
	googleKey   = regexp.MustCompile(`^https?://(lh\d+\.googleusercontent\.com)/([^/?=]{20,})(?:=[^/?]*)?$`)

	// smallerCopy is the end of the name of a copy that WordPress or Windows Live Writer made.
	smallerCopy = regexp.MustCompile(`-\d+x\d+(\.\w+)$`)
	thumbCopy   = regexp.MustCompile(`[_-]thumb(\d*)$`)

	imageTypes    = []string{".jpg", ".jpeg", ".png", ".gif"}
	documentTypes = []string{".pdf", ".doc", ".docx", ".kml", ".kmz", ".gpx"}
)

// fileAddress returns the address that identifies a file. It is the same for all sizes of a Google photo, and for all
// hosts of the old site. It is empty if the address is not of a file that can be here.
func fileAddress(address string) string {
	address = strings.TrimSpace(address)
	if strings.HasPrefix(address, "//") {
		address = "http:" + address
	}
	if match := googlePhoto.FindStringSubmatch(address); match != nil {
		return "https://" + match[1] + "/" + match[2] + "/s1600/" + match[3]
	}
	if match := googleKey.FindStringSubmatch(address); match != nil {
		return "https://" + match[1] + "/" + match[2] + "=s1600"
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || isIcon(u) {
		return ""
	}
	if !isOldHost(u) {
		return address
	}
	name, ok := strings.CutPrefix(u.Path, "/wp-content/uploads/")
	if !ok && strings.EqualFold(u.Hostname(), "static.veloufa.ru") {
		name, ok = strings.TrimPrefix(u.Path, "/"), true
	}
	if !ok || name == "" {
		return ""
	}
	return uploads + name
}

func isOldHost(u *url.URL) bool { return slices.Contains(oldHosts, strings.ToLower(u.Hostname())) }

// isIcon is true for the smilies and the service images of WordPress and of the forum.
func isIcon(u *url.URL) bool {
	return (isOldHost(u) || strings.EqualFold(u.Hostname(), "forum.veloufa.ru")) && iconPaths.MatchString(u.Path)
}

func isGoogle(address string) bool {
	return googlePhoto.MatchString(address) || googleKey.MatchString(address)
}

// photoAddress returns the address of the photo that an image shows. If the image is a link to a larger version
// of the same photo, it is the larger one, and isSame is true. The link can be empty.
func photoAddress(image, link string) (address string, isSame bool) {
	address = fileAddress(image)
	larger := linkedFile(link)
	if address == "" || !hasType(larger, imageTypes) && !isGoogle(larger) {
		return address, false
	}
	if photoName(address) != photoName(larger) {
		return address, false
	}
	return larger, true
}

// photoName ignores the parts of an address that are different in the versions of one photo.
func photoName(address string) string {
	if match := googlePhoto.FindStringSubmatch(address); match != nil {
		return match[2]
	}
	base := smallerCopy.ReplaceAllString(address, "$1")
	return thumbCopy.ReplaceAllString(strings.TrimSuffix(base, path.Ext(base)), "$1")
}

// linkedFile returns the address of an image or a document that a link opens. For all other links it is empty.
func linkedFile(link string) string {
	address := fileAddress(link)
	if isGoogle(address) || strings.HasPrefix(address, uploads) && (hasType(address, imageTypes) || hasType(address, documentTypes)) {
		return address
	}
	return ""
}

func hasType(address string, types []string) bool {
	return slices.Contains(types, strings.ToLower(path.Ext(address)))
}
