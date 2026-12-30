package datacenter

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/tudorhulban/analytics77/domain/site"
)

func (dc *DataCenter) String() string {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	var b strings.Builder

	fmt.Fprintf(
		&b,
		"DataCenter: %d registr%s\n",

		len(dc.data),
		func() string {
			if len(dc.data) == 1 {
				return "y"
			}

			return "ies"
		}(),
	)

	keys := make([]site.SiteName, 0, len(dc.data))

	for dcSiteName := range dc.data {
		keys = append(keys, dcSiteName)
	}

	slices.Sort(keys)

	for _, siteName := range keys {
		fmt.Fprintf(&b, "\n[%s]\n", siteName)

		fmt.Fprintf(
			&b,
			"\n[%s]\n",
			dc.data[siteName].Site.Name,
		)
	}

	return b.String()
}

func (dc *DataCenter) Snapshot(w io.Writer) error {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	// Gather and sort sites for stable ordering
	sites := make([]site.Site, 0, len(dc.data))
	for _, dcSite := range dc.data {
		sites = append(sites, dcSite.Site)
	}

	// Sort stably by site name/string representation
	slices.SortFunc(
		sites,
		func(a, b site.Site) int {
			return cmp.Compare(a.String(), b.String())
		},
	)

	for _, item := range sites {
		if _, errPrintSite := fmt.Fprintf(w, "[Site: %s]\n", item.String()); errPrintSite != nil {
			return errPrintSite
		}

		dcSite := dc.data[item.Name]
		if errPrinRegistry := dcSite.Data.Snapshot(w); errPrinRegistry != nil {
			return errPrinRegistry
		}
	}

	return nil
}
