package helpers

import (
	"fmt"
	"io"
	"os"
)

// ReaderFromPath verifies that path exists and is not a directory, then opens
// it as an io.ReadCloser (*os.File implements both io.Reader and io.ReadCloser).
//
// Example:
//
//	r, err := ReaderFromPath("/tmp/data.json")
//	if err != nil {
//		return err
//	}
//	defer r.Close()
func ReaderFromPath(path string) (io.ReadCloser, error) {
	info, errPathExists := os.Stat(path)
	if errPathExists != nil {
		return nil,
			fmt.Errorf("stat file: %w", errPathExists)
	}

	if info.IsDir() {
		return nil,
			fmt.Errorf("path is a directory: %s", path)
	}

	f, errOpenPath := os.Open(path)
	if errOpenPath != nil {
		return nil,
			fmt.Errorf("open file: %w", errOpenPath)
	}

	return f, nil
}
