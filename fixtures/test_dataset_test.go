package fixtures

import (
	"strconv"
	"testing"
	"time"

	"github.com/tudorhulban/analytics77/helpers"
)

func TestNewDataset(t *testing.T) {
	version := strconv.Itoa(int(time.Now().UTC().Unix()))

	NewDataset(t,
		&ParamsNewDataset{
			Version: version,

			MaxNumberBrowsers:         77,
			MaxNumberOperatingSystems: 55,
		},

		// os.Stdout,
		&helpers.SuffixWriter{
			Suffix: version,
		},
	)
}
