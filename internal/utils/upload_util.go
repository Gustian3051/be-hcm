package utils

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

const (
	// MaxUploadBytes is the size limit of a single uploaded file.
	MaxUploadBytes = 10 << 20
	// MaxRequestBytes bounds a whole request, including several files.
	MaxRequestBytes = 25 << 20
)

var ErrInvalidUpload = errors.New("invalid file")

// Only formats that a browser never runs as a page are accepted.
var uploadTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
}

// detectUploadType returns the type found in the file content. The name and the
// Content-Type sent by the client are not trusted.
func detectUploadType(header *multipart.FileHeader, file multipart.File) (string, error) {
	if header.Size > MaxUploadBytes {
		return "", fmt.Errorf("%w: larger than %d MB", ErrInvalidUpload, MaxUploadBytes>>20)
	}
	head := make([]byte, 512)
	n, err := file.Read(head)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read file: %w", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("rewind file: %w", err)
	}
	contentType := http.DetectContentType(head[:n])
	if !uploadTypes[contentType] {
		return "", fmt.Errorf("%w: only PDF, JPG and PNG are allowed", ErrInvalidUpload)
	}
	return contentType, nil
}
