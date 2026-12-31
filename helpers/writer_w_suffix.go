package helpers

import (
	"os"
	"strings"
)

type SuffixWriter struct {
	FileHandler *os.File
	Suffix      string
}

func (w *SuffixWriter) Write(p []byte) (int, error) {
	if w.FileHandler == nil {
		suffix := "." + strings.TrimPrefix(w.Suffix, ".")

		f, err := os.Create("export" + suffix) //nolint:gosec
		if err != nil {
			return 0, err
		}

		w.FileHandler = f
	}

	return w.FileHandler.Write(p)
}
