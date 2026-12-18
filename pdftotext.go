package pdftotext

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"os"
	"path/filepath"
	"sync"
)

//go:embed pdftotext.gz
var bin []byte

var once = sync.OnceValues(func() (string, error) {
	gz, err := gzip.NewReader(bytes.NewReader(bin))
	if err != nil {
		return "", err
	}

	dst, err := os.Create(filepath.Join(os.TempDir(), "go-olytico-com-pdftotext"))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(dst, gz); err != nil {
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(dst.Name(), 0o755); err != nil {
		return "", err
	}
	return dst.Name(), nil
})

func Path() (string, error) {
	return once()
}
