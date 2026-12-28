package datacenter

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/tudorhulban/analytics77/domain/site"
)

func (dc *DataCenter) ImportConfig(r io.Reader) error {
	var payload struct {
		DefaultIANALocation  string          `json:"default_iana_location"`
		DefaultSiteToPresent site.SiteName   `json:"default_site_to_present"`
		SiteNames            []site.SiteName `json:"site_names"`
	}

	if errDecode := json.NewDecoder(r).Decode(&payload); errDecode != nil {
		return errDecode
	}

	if payload.DefaultIANALocation != "" {
		if _, errLoadLocation := time.LoadLocation(payload.DefaultIANALocation); errLoadLocation != nil {
			return fmt.Errorf(
				"invalid default IANA location %q: %w",

				payload.DefaultIANALocation,
				errLoadLocation,
			)
		}
	}

	dc.mu.Lock()
	defer dc.mu.Unlock()

	dc.DefaultIANALocation = payload.DefaultIANALocation
	dc.DefaultSiteToPresent = payload.DefaultSiteToPresent

	if dc.data == nil {
		dc.data = make(map[site.SiteName]*DCSite)
	}

	for _, siteName := range payload.SiteNames {
		if errAddSite := dc.AddSite(
			site.Site{
				Name: siteName,
			},
		); errAddSite != nil {
			return errAddSite
		}
	}

	return nil
}
