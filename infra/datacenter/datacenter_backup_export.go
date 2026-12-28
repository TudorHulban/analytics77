package datacenter

import (
	"encoding/json"
	"io"

	"github.com/tudorhulban/analytics77/domain"
	"github.com/tudorhulban/analytics77/domain/site"
)

func (dc *DataCenter) ExportConfiguration(w io.Writer) error {
	dc.mu.RLock()

	payload := struct {
		DefaultIANALocation  string          `json:"default_iana_location"`
		DefaultSiteToPresent site.SiteName   `json:"default_site_to_present"`
		SiteNames            []site.SiteName `json:"site_names"`
	}{
		DefaultIANALocation:  dc.DefaultIANALocation,
		DefaultSiteToPresent: dc.DefaultSiteToPresent,
		SiteNames:            dc.GetSiteNames(),
	}

	dc.mu.RUnlock()

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	return enc.Encode(payload)
}

func (dc *DataCenter) ExportSites(version string, w io.Writer) error {
	dc.mu.RLock()

	for _, dcSite := range dc.data {
		if errExport := dcSite.Data.Export(
			string(dcSite.Site.Name)+domain.FieldSeparator+dcSite.Site.SiteLocation,
			version,
			w,
		); errExport != nil {
			return errExport
		}
	}

	dc.mu.RUnlock()

	return nil
}

func (dc *DataCenter) ExportFull(version string, w io.Writer) error {
	if errExportConfiguration := dc.ExportConfiguration(w); errExportConfiguration != nil {
		return errExportConfiguration
	}

	return dc.ExportSites(version, w)
}
