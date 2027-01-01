package phpbb

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

// Attachment is a photo or a file of a post.
type Attachment struct {
	// Name is the name that the author gave.
	Name    string
	Comment string
	// Address is the page of the file on this site. If it is empty, the post shows only the name.
	Address string
	Size    int
	// Preview is only for a photo.
	Preview media.Image
	// IsLost is true if the old forum has no good file.
	IsLost bool

	// file is the name in the directory of the attachments.
	file, extension string
}

var photoExtensions = []string{"jpg", "jpeg", "png", "gif"}

func (a Attachment) isPhoto() bool { return a.Preview.Name != "" }

// figure shows the whole preview. In a link of the author, the photo opens the address of that link.
func (a Attachment) figure(inLink bool) string {
	caption := ""
	if a.Comment != "" {
		caption = "<figcaption>" + textHTML(a.Comment) + "</figcaption>"
	}
	content := a.image()
	if !inLink {
		content = anchor(a.Address, "", content)
	}
	return "<figure>" + content + caption + "</figure>"
}

func (a Attachment) tile() string {
	if a.Comment != "" {
		return a.figure(false)
	}
	return anchor(a.Address, "", a.image())
}

const photoStart = `<img src="`

func (a Attachment) image() string {
	return fmt.Sprintf(photoStart+`%s" width="%d" height="%d" alt="%s" loading="lazy">`,
		html.EscapeString(media.ForumURL(a.Preview.Name)), a.Preview.Width, a.Preview.Height, html.EscapeString(a.Name))
}

// line shows a file, or the name of an attachment without a file.
func (a Attachment) line(inLink bool) string {
	text := ""
	switch {
	case a.IsLost:
		text = attachmentText(a.Name + " (файл не сохранился)")
	case a.Address == "":
		text = attachmentText(a.Name)
	case inLink:
		text = html.EscapeString(a.Name + " · " + fileSize(a.Size))
	default:
		text = anchor(a.Address, ` download="`+html.EscapeString(a.Name)+`"`, html.EscapeString(a.Name)) + " · " + fileSize(a.Size)
	}
	if a.Comment != "" {
		text += " — " + textHTML(a.Comment)
	}
	return text
}

func attachmentText(name string) string { return html.EscapeString("Вложение: " + name) }

func fileSize(size int) string {
	const kilobyte = 1024
	if kilobytes := max(1, int(math.Round(float64(size)/kilobyte))); kilobytes < kilobyte {
		return fmt.Sprintf("%d КБ", kilobytes)
	}
	megabytes := strings.TrimSuffix(fmt.Sprintf("%.1f", float64(size)/kilobyte/kilobyte), ".0")
	return strings.Replace(megabytes, ".", ",", 1) + " МБ"
}

// showsPhoto is true if the HTML of a post has a photo from the attachments.
func showsPhoto(content string) bool { return strings.Contains(content, photoStart+media.ForumURL("")) }

// attachmentsBelow shows the attachments that have no tag in the text, the oldest first.
func (c *converter) attachmentsBelow() string {
	var photos []Attachment
	var files strings.Builder
	for i, a := range slices.Backward(c.attachments) {
		switch {
		case c.placed[i]:
		case a.isPhoto():
			photos = append(photos, a)
		default:
			files.WriteString("<li>" + a.line(false) + "</li>")
		}
	}
	var b strings.Builder
	if len(photos) == 1 {
		b.WriteString(photos[0].figure(false))
	} else if len(photos) > 1 {
		b.WriteString(`<div class="post-tiles">`)
		for _, a := range photos {
			b.WriteString(a.tile())
		}
		b.WriteString("</div>")
	}
	if files.Len() > 0 {
		b.WriteString(`<ul class="post-files">` + files.String() + "</ul>")
	}
	return b.String()
}

// attachment finds the file by its name, because in some old posts the number is of a different file.
func (c *converter) attachment(n *node, inLink bool) string {
	name := strings.TrimSpace(n.text)
	number, err := strconv.Atoi(n.option)
	if err != nil || number < 0 || number >= len(c.attachments) || c.attachments[number].Name != name {
		number = -1
		// Two files can have the same name.
		for i, a := range c.attachments {
			if a.Name == name && (number < 0 || c.placed[number] && !c.placed[i]) {
				number = i
			}
		}
	}
	content := attachmentText(name)
	if number >= 0 {
		c.placed[number] = true
		if c.attachments[number].isPhoto() {
			return c.attachments[number].figure(inLink)
		}
		content = c.attachments[number].line(inLink)
	}
	return attachmentSpan(content)
}

func attachmentSpan(content string) string {
	return `<span class="post-attachment">` + content + "</span>"
}

// isBlock is true if a node has its own space above and below.
func (c *converter) isBlock(n *node) bool {
	switch n.tag {
	case "attachment":
		return slices.ContainsFunc(c.attachments, func(a Attachment) bool {
			return a.isPhoto() && a.Name == strings.TrimSpace(n.text)
		})
	case "img":
		return !c.isLost(n) && !isInline(c.copyOf(n))
	case "url":
		// The space around a picture is the same with a link.
		return slices.ContainsFunc(n.children, c.isBlock) && !slices.ContainsFunc(n.children, func(child *node) bool {
			return !c.isBlock(child) && (child.tag != tagText || strings.TrimSpace(child.text) != "")
		})
	}
	return slices.Contains(blockTags, n.tag)
}

// damagedError is a problem of one attachment, not of this computer.
type damagedError string

func (e damagedError) Error() string { return string(e) }

const errNoFile = damagedError("нет файла")

// saveAttachments finds the file of each attachment and writes it for the site. A trial only reads the files.
func (im *importer) saveAttachments(ctx context.Context) error {
	root, err := os.OpenRoot(im.FilesDir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	group, ctx := workers(ctx)
	type result struct {
		post       int64
		attachment *Attachment
		problem    error
	}
	var results []*result
	for _, p := range im.data.posts {
		for i := range p.text.Attachments {
			r := &result{post: p.id, attachment: &p.text.Attachments[i]}
			results = append(results, r)
			group.Go(func() error {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				err := im.saveAttachment(root, r.attachment)
				if _, ok := errors.AsType[damagedError](err); ok {
					r.problem, r.attachment.IsLost = err, true
					return nil
				}
				if err != nil {
					return fmt.Errorf("attachment %q of the post %d: %w", r.attachment.file, r.post, err)
				}
				return nil
			})
		}
	}
	if err := group.Wait(); err != nil {
		return err
	}
	// An attachment that the site does not serve is neither found nor missing.
	isFound, isMissing := false, false
	for _, r := range results {
		if errors.Is(r.problem, errNoFile) {
			isMissing = true
		} else if r.problem != nil || r.attachment.Address != "" {
			isFound = true
		}
		if r.problem != nil {
			im.report.lostFiles = append(im.report.lostFiles, record{r.post, fmt.Sprintf("%s (%v)", r.attachment.Name, r.problem)})
		}
	}
	if isMissing && !isFound {
		return fmt.Errorf("в папке «%s» нет ни одного вложения старого форума: проверьте флаг -files", im.FilesDir)
	}
	return nil
}

// workers leaves a half of the processors to the site.
func workers(ctx context.Context) (*errgroup.Group, context.Context) {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(max(1, runtime.GOMAXPROCS(0)/2))
	return group, ctx
}

func (im *importer) saveAttachment(root *os.Root, a *Attachment) error {
	isPhoto := slices.Contains(photoExtensions, a.extension)
	if !isPhoto && !media.IsForumFile(a.extension) {
		return nil
	}
	content, err := readFile(root, a.file)
	if err != nil {
		return err
	}
	if isPhoto {
		return im.savePhoto(a, content)
	}
	name := media.Name(content, a.extension)
	a.Address, a.Size = media.ForumURL(name), len(content)
	return im.saveFile(name, func() ([]byte, error) { return content, nil })
}

// readFile returns a damagedError if the old forum has no good file with this name.
func readFile(root *os.Root, name string) ([]byte, error) {
	if name == "" || name != filepath.Base(name) || !filepath.IsLocal(name) || name == "." {
		return nil, errNoFile
	}
	content, err := root.ReadFile(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, errNoFile
	case err == nil && len(content) == 0:
		return nil, damagedError("пустой файл")
	}
	return content, err
}

func (im *importer) savePhoto(a *Attachment, content []byte) error {
	if err := media.Verify(content); err != nil {
		return damagedError("фото не читается")
	}
	name, err := media.ImageName(content)
	if err != nil {
		return err
	}
	orientation := media.ReadOrientation(content)
	previews, err := media.Previews(name, content, orientation, media.Thumbnail)
	if err != nil {
		return err
	}
	a.Address, a.Size, a.Preview = media.ForumURL(name), len(content), previews[0]
	if err := im.saveFile(name, func() ([]byte, error) { return content, nil }); err != nil || a.Preview.Name == name {
		return err
	}
	return im.saveFile(a.Preview.Name, func() ([]byte, error) { return media.Resize(content, a.Preview, orientation) })
}

// saveFile makes the content only if the site does not have the file.
func (im *importer) saveFile(name string, content func() ([]byte, error)) error {
	if im.Trial {
		return nil
	}
	dir := media.ForumDir(im.MediaDir)
	if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) { //nolint:gosec // the name is a hash
		return err
	}
	b, err := content()
	if err != nil {
		return err
	}
	return media.Save(dir, name, b)
}
