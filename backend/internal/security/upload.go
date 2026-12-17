package security

import (
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
)

const MaxUploadBytes int64 = 5 << 20

var (
	ErrEmptyFile       = errors.New("uploaded file is empty")
	ErrFileTooLarge    = errors.New("uploaded file exceeds 5 MiB limit")
	ErrUnsupportedType = errors.New("only JPEG, PNG, and WebP images are accepted")
	safeFilenameRe     = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

func IsSafeFilename(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > 128 {
		return false
	}
	return safeFilenameRe.MatchString(name)
}

func SaveValidatedImage(root *os.Root, r io.Reader, maxBytes int64) (string, string, error) {
	if maxBytes <= 0 {
		maxBytes = MaxUploadBytes
	}
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return "", "", err
	}
	if len(data) == 0 {
		return "", "", ErrEmptyFile
	}
	if int64(len(data)) > maxBytes {
		return "", "", ErrFileTooLarge
	}

	mimeType := http.DetectContentType(data)
	ext, ok := allowedRasterExt(mimeType)
	if !ok {
		return "", "", ErrUnsupportedType
	}

	id, err := RandomHex(16)
	if err != nil {
		return "", "", err
	}
	filename := id + ext

	f, err := root.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return "", "", err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = root.Remove(filename)
		return "", "", err
	}
	if err := f.Close(); err != nil {
		_ = root.Remove(filename)
		return "", "", err
	}
	return filename, mimeType, nil
}

func allowedRasterExt(mimeType string) (string, bool) {
	switch mimeType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}
