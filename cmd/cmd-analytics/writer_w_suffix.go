package main

import (
	"os"
	"strings"
)

type suffixWriter struct {
	f      *os.File
	suffix string
}

func (w *suffixWriter) Write(p []byte) (int, error) {
	if w.f == nil {
		suffix := "." + strings.TrimPrefix(w.suffix, ".")

		f, err := os.Create("export" + suffix) //nolint:gosec
		if err != nil {
			return 0, err
		}

		w.f = f
	}

	return w.f.Write(p)
}
