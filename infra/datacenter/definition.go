package datacenter

import (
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
	defaultTimeNow func() time.Time

	DefaultIANALocation string `json:"default_iana_location"`
	// TODO: add user option
	DefaultSiteToPresent site.SiteName `json:"default_site_to_present"`

	mu sync.RWMutex
}

type ParamsNewDataCenter struct {
	DefaultIANALocation  string
	DefaultSiteToPresent string
	DefaultTimeNow       func() time.Time

	Sites []*site.Site
}

func NewDataCenter(params ParamsNewDataCenter, options ...Option) (*DataCenter, error) {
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

		DefaultIANALocation:  params.DefaultIANALocation,
		defaultTimeNow:       params.DefaultTimeNow,
		DefaultSiteToPresent: defaultSite,
	}

	for _, option := range options {
		if option != nil {
			option(&result)
		}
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
