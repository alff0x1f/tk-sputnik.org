// Package media keeps files under the hash of their content.
package media

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	// These formats are permitted.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"path/filepath"
)

// ImageName returns the file name for an image. The content of a file with this name never changes.
func ImageName(content []byte) (string, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return "", fmt.Errorf("read image: %w", err)
	}
	return Name(content, format), nil
}

// Name returns the file name for a content of any type.
func Name(content []byte, extension string) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:]) + "." + extension
}

// Save writes a file with a name from this package. An existing file has the same content and stays.
func Save(dir, name string, content []byte) (err error) {
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	// The rename makes sure that nobody sees a part of the file.
	file, err := os.CreateTemp(dir, ".new-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(file.Name())
		}
	}()
	_, err = file.Write(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), target)
}
