package phpbb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	// imagesTable connects the addresses of the pictures with the files. It is not a part of the copy from MySQL.
	imagesTable = "images"
	// suspectAddresses is the count of addresses that makes a file suspect. Different pictures rarely have the same content.
	suspectAddresses = 3
	progressStep     = 200
)

// falseImages are the hashes of the images that servers send in place of a deleted picture. A person adds them after
// a look at the report of the download.
var falseImages = []string{
	// images.vfl.ru: «Изображение было удалено».
	"ec872606e266d9774a98276ab0d9e19a1155304c8180a879fedb7189ffde59f1",
	// i.ebayimg.com: a gray icon of a photo.
	"a567462f4edd496bdf5cd00da5bbde64131c283e3cf396bfd58c0fac26b13d9a",
	// Empty images of one pixel.
	"930591cf63c1daebf4940e18a61a0e724034de328edf4d5354f7867609ecbc73",
	"3eb10792d1f0c7e07e7248273540f1952d9a5a2996f4b5df70ab026cd9f05517",
	"6c3214d6018fdf7cdbb81da19ec79b78f2f5d142b4e61b4cd8d5e17fe5b77189",
	"b2417070d2bf6f9b3fcfa9c4b2c602d4b76067f53134dfcfd1d2a14af0655f81",
}

func isFalseImage(name string) bool {
	hash, _, _ := strings.Cut(name, ".")
	return slices.Contains(falseImages, hash)
}

// ImagesOptions are the places of the download. FilesDir has the attachments of the old forum, ImagesDir gets the pictures.
// SiteDir has the files of the old site. If it is empty, their addresses go to the network.
type ImagesOptions struct {
	Schema, FilesDir, SiteDir, ImagesDir string
	Client                               *http.Client
}

// Images downloads the pictures of the posts that are on other servers. It gets only what is missing.
func Images(ctx context.Context, pool *pgxpool.Pool, options ImagesOptions, report io.Writer) error {
	var data *forumData
	table := pgx.Identifier{options.Schema, imagesTable}.Sanitize()
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := checkCopy(ctx, tx, options.Schema); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS "+table+" (address text PRIMARY KEY, name text NOT NULL)"); err != nil {
			return fmt.Errorf("create table: %w", err)
		}
		var err error
		data, err = read(ctx, tx, options.Schema, newReport())
		return err
	})
	if err != nil {
		return err
	}
	attachments, err := readFileNames(ctx, pool, options.Schema)
	if err != nil {
		return fmt.Errorf("read attachments: %w", err)
	}
	root, err := os.OpenRoot(options.FilesDir)
	if err != nil {
		return fmt.Errorf("нет папки «%s» с вложениями старого форума: укажите её флагом -files", options.FilesDir)
	}
	defer func() { _ = root.Close() }()
	var site *os.Root
	if options.SiteDir != "" {
		if site, err = os.OpenRoot(options.SiteDir); err != nil {
			return fmt.Errorf("нет папки «%s» с файлами старого сайта: укажите её флагом -site", options.SiteDir)
		}
		defer func() { _ = site.Close() }()
	}
	names, err := readImages(ctx, pool, options.Schema)
	if err != nil {
		return fmt.Errorf("read the list of pictures: %w", err)
	}
	known, missing, err := checkFiles(options.ImagesDir, names)
	if err != nil {
		return err
	}
	if len(known) == 0 && len(missing) > 0 {
		return fmt.Errorf("в папке «%s» нет ни одной картинки из таблицы %s: проверьте флаг -images. Если папка потеряна, удалите таблицу и запустите команду ещё раз",
			options.ImagesDir, table)
	}

	pictures, saved := collectPictures(data.posts), 0
	d := downloader{
		client: options.Client,
		known:  known,
		local: func(id int64) ([]byte, error) {
			content, err := readFile(root, attachments[id])
			if _, ok := errors.AsType[damagedError](err); err != nil && !ok {
				return nil, fatalError{err}
			}
			return content, err
		},
		site: func(name string) ([]byte, error) {
			if site == nil {
				return nil, fs.ErrNotExist
			}
			return site.ReadFile(name)
		},
		progress: func(count int) {
			if count%progressStep == 0 {
				_, _ = fmt.Fprintf(report, "Проверено картинок: %d из %d\n", count, len(pictures))
			}
		},
	}
	saves := make(chan struct{}, 1)
	d.save = func(address, name string, content []byte) error {
		saves <- struct{}{}
		defer func() { <-saves }()
		// The file comes first, so each row has its file also after a stop.
		if err := media.Save(options.ImagesDir, name, content); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, "INSERT INTO "+table+" (address, name) VALUES ($1, $2) ON CONFLICT (address) DO UPDATE SET name = excluded.name",
			address, name); err != nil {
			return err
		}
		names[address] = name
		delete(missing, address)
		saved++
		return nil
	}
	lost, err := d.run(ctx, pictures)
	if err != nil {
		return err
	}
	// These files are lost and nobody has them now. With their rows, the import would stop each time.
	if _, err := pool.Exec(ctx, "DELETE FROM "+table+" WHERE address = ANY($1)", slices.Collect(maps.Keys(missing))); err != nil {
		return fmt.Errorf("delete the lost files: %w", err)
	}
	maps.DeleteFunc(names, func(address, _ string) bool { return missing[address] })
	return writeImagesReport(report, pictures, lost, saved, names)
}

func writeImagesReport(w io.Writer, pictures []*picture, lost map[*picture]error, saved int, names map[string]string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "\nКартинок: %d, с файлом: %d, без файла: %d. Сохранено сейчас: %d\n", len(pictures), len(pictures)-len(lost), len(lost), saved)
	if len(lost) > 0 {
		b.WriteString("\nБез файла:\n")
	}
	for _, p := range pictures {
		if err := lost[p]; err != nil {
			fmt.Fprintf(&b, "  %s: %v, посты %s\n", p.tag(), err, joinIDs(p.posts))
		}
	}
	addresses := map[string][]string{}
	for address, name := range names {
		if !isFalseImage(name) {
			addresses[name] = append(addresses[name], address)
		}
	}
	maps.DeleteFunc(addresses, func(_ string, list []string) bool { return len(list) < suspectAddresses })
	if len(addresses) > 0 {
		b.WriteString("\nОдин файл с разных адресов. Если это заглушка «картинка удалена», добавьте её хеш в falseImages:\n")
	}
	for _, name := range slices.Sorted(maps.Keys(addresses)) {
		list := slices.Sorted(slices.Values(addresses[name]))
		fmt.Fprintf(&b, "  %s, адресов: %d\n    %s\n", name, len(list), strings.Join(list[:suspectAddresses], "\n    "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// collectPictures returns the pictures with different lists of addresses in the order of the posts.
func collectPictures(posts []oldPost) []*picture {
	var pictures []*picture
	known := map[string]*picture{}
	for _, post := range posts {
		root, _ := parse(post.text.Source, post.text.UID)
		for _, n := range picturesIn(root) {
			key := strings.Join(n.addresses, "\n")
			p := known[key]
			if p == nil {
				p = &picture{addresses: n.addresses}
				known[key] = p
				pictures = append(pictures, p)
			}
			if !slices.Contains(p.posts, post.id) {
				p.posts = append(p.posts, post.id)
			}
		}
	}
	return pictures
}

// checkFiles divides the addresses into those with a file and those that lost it. A false image is in neither.
func checkFiles(dir string, names map[string]string) (known, missing map[string]bool, err error) {
	known, missing = map[string]bool{}, map[string]bool{}
	for address, name := range names {
		if isFalseImage(name) {
			continue
		}
		_, err := os.Stat(filepath.Join(dir, name))
		switch {
		case err == nil:
			known[address] = true
		case errors.Is(err, fs.ErrNotExist):
			missing[address] = true
		default:
			return nil, nil, err
		}
	}
	return known, missing, nil
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// readImages returns the file name of each downloaded address.
func readImages(ctx context.Context, db querier, schema string) (map[string]string, error) {
	return readMap[string](ctx, db, "SELECT address, name FROM "+pgx.Identifier{schema, imagesTable}.Sanitize())
}

// readFileNames returns the name on the disk for each attachment.
func readFileNames(ctx context.Context, db querier, schema string) (map[int64]string, error) {
	return readMap[int64](ctx, db, "SELECT attach_id, physical_filename FROM "+pgx.Identifier{schema, "attachments"}.Sanitize())
}

func readMap[K comparable](ctx context.Context, db querier, query string) (map[K]string, error) {
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	result := map[K]string{}
	var key K
	var value string
	_, err = pgx.ForEachRow(rows, []any{&key, &value}, func() error {
		result[key] = value
		return nil
	})
	return result, err
}

func checkCopy(ctx context.Context, tx pgx.Tx, schema string) error {
	var hasCopy bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", pgx.Identifier{schema, "avatars"}.Sanitize()).Scan(&hasCopy); err != nil {
		return fmt.Errorf("check the database: %w", err)
	}
	if !hasCopy {
		return fmt.Errorf("в схеме «%s» нет полной копии старого форума: сначала запустите phpbb-copy этой версии", schema)
	}
	return nil
}

// checkPictures stops the import if the pictures are not here. If not, it would replace all of them in the posts with text.
func (im *importer) checkPictures(ctx context.Context) error {
	table := im.Schema + "." + imagesTable
	var hasTable bool
	if err := im.tx.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", pgx.Identifier{im.Schema, imagesTable}.Sanitize()).Scan(&hasTable); err != nil {
		return fmt.Errorf("check the pictures: %w", err)
	}
	if !hasTable {
		return fmt.Errorf("нет таблицы %s с картинками других сайтов: сначала запустите phpbb-images", table)
	}
	if info, err := os.Stat(im.ImagesDir); err != nil || !info.IsDir() {
		return fmt.Errorf("нет папки «%s» с картинками других сайтов: укажите её флагом -images или запустите phpbb-images", im.ImagesDir)
	}
	names, err := readImages(ctx, im.tx, im.Schema)
	if err != nil {
		return fmt.Errorf("read the list of pictures: %w", err)
	}
	if len(names) == 0 {
		return fmt.Errorf("таблица %s пустая: сначала запустите phpbb-images", table)
	}
	_, missing, err := checkFiles(im.ImagesDir, names)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		first := slices.Min(slices.Collect(maps.Keys(missing)))
		return fmt.Errorf("в папке «%s» нет файлов из таблицы %s, адресов: %d, например %s (%s). Проверьте флаг -images или запустите phpbb-images ещё раз",
			im.ImagesDir, table, len(missing), names[first], first)
	}
	return nil
}

// savePictures writes the pictures that the posts show. A trial only reads them.
func (im *importer) savePictures(ctx context.Context) error {
	names, err := readImages(ctx, im.tx, im.Schema)
	if err != nil {
		return err
	}
	maps.DeleteFunc(names, func(_, name string) bool { return isFalseImage(name) })
	// Many addresses can have the same file.
	files, addresses := map[string]*Attachment{}, map[string]string{}
	for _, p := range collectPictures(im.data.posts) {
		for _, address := range p.addresses {
			if name := names[address]; name != "" {
				files[name] = &Attachment{Name: pictureName}
				addresses[address] = name
				break
			}
		}
	}
	root, err := os.OpenRoot(im.ImagesDir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	group, ctx := workers(ctx)
	for name, a := range files {
		group.Go(func() error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			content, err := readFile(root, name)
			if err == nil {
				err = im.savePhoto(a, content)
			}
			if err != nil {
				return fmt.Errorf("картинка %s в папке «%s»: %w", name, im.ImagesDir, err)
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	im.pictures = make(map[string]Attachment, len(addresses))
	for address, name := range addresses {
		im.pictures[address] = *files[name]
	}
	return nil
}
