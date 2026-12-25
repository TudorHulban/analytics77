package datacenter

import (
	"encoding/json"
	"io"

	"github.com/tudorhulban/analytics77/domain/site"
)

func (dc *DataCenter) ExportConfiguration(w io.Writer) error {
	dc.mu.RLock()

	payload := struct {
		DefaultIANALocation  string        `json:"default_iana_location"`
		DefaultSiteToPresent site.SiteName `json:"default_site_to_present"`
	}{
		DefaultIANALocation:  dc.DefaultIANALocation,
		DefaultSiteToPresent: dc.DefaultSiteToPresent,
	}

	dc.mu.RUnlock()

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(payload)
}
