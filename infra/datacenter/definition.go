package datacenter

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/tudorhulban/analytics77/domain/registry"
	"github.com/tudorhulban/analytics77/domain/site"
	"github.com/tudorhulban/analytics77/fixtures"
	"github.com/tudorhulban/hxerrors"
)

type DCSite struct {
	Data *registry.Registry
	Site site.Site
}

// Stores records in UTC times. Given this all methods should receive UTC times.
type DataCenter struct {
	data map[site.SiteName]*DCSite

	// used in case of automatic site creation.
	defaultTimeNow       func() time.Time
	defaultIANALocation  string
	DefaultSiteToPresent site.SiteName // TODO: add user option

	mu sync.RWMutex
}

type ParamsNewDataCenter struct {
	DefaultIANALocation  string
	DefaultSiteToPresent string
	DefaultTimeNow       func() time.Time

	Sites []*site.Site
}

func NewDataCenter(params ParamsNewDataCenter) (*DataCenter, error) {
	if len(params.DefaultIANALocation) == 0 {
		params.DefaultIANALocation = fixtures.DefaultLocationIANA
	}

	if params.DefaultTimeNow == nil {
		params.DefaultTimeNow = func() time.Time {
			return time.Now().UTC()
		}
	}

	var defaultSite site.SiteName

	if len(params.DefaultSiteToPresent) > 0 {
		defaultSite = site.SiteName(params.DefaultSiteToPresent)
	} else if len(params.Sites) > 0 {
		defaultSite = params.Sites[0].Name
	}

	result := DataCenter{
		data: map[site.SiteName]*DCSite{},

		defaultIANALocation:  params.DefaultIANALocation,
		defaultTimeNow:       params.DefaultTimeNow,
		DefaultSiteToPresent: defaultSite,
	}

	for _, item := range params.Sites {
		if errAdd := result.AddSite(*item); errAdd != nil {
			return nil,
				errAdd
		}
	}

	return &result,
		nil
}

func (dc *DataCenter) AddSite(item site.Site) error {
	if len(item.Name) == 0 {
		return hxerrors.ErrInvalidInput{
			Issue:      hxerrors.ErrNilInput{},
			InputValue: item,
			InputName:  "site",
			Caller:     "AddSite",
		}
	}

	if len(dc.DefaultSiteToPresent) == 0 {
		dc.DefaultSiteToPresent = item.Name
	}

	if _, exists := dc.data[item.Name]; !exists {
		dc.data[item.Name] = &DCSite{
			Site: item,
			Data: registry.NewRegistry(
				int8(dc.defaultTimeNow().UTC().Month()), //nolint:gosec
			),
		}
	}

	return nil
}

// Advance is not safe for concurrent callers.
func (dc *DataCenter) Advance(sites ...site.Site) {
	for _, item := range sites {
		if dcSite, exists := dc.data[item.Name]; exists {
			dcSite.Data.Advance()
		}
	}
}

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
