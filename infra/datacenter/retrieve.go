package datacenter

import (
	"github.com/tudorhulban/analytics77/domain/registry"
	"github.com/tudorhulban/analytics77/domain/site"
)

// GetRegistry returns the Registry for the given site.
// If the site does not exist, it returns nil.
//
// This method uses a read lock because it does not mutate the DataCenter.
// The caller must treat the returned pointer as read‑only unless they
// explicitly coordinate ingestion through AddEvents.
func (dc *DataCenter) GetRegistry(siteName site.SiteName) (*registry.Registry, bool) {
	dc.mu.RLock()
	defer dc.mu.RUnlock()

	if dcSite, exists := dc.data[siteName]; exists {
		return dcSite.Data, true
	}

	return nil, false
}

// ListSites returns a snapshot of all sites currently present in the DataCenter.
// The returned slice is a copy of the map keys and is safe for the caller to use.
// This method acquires a read lock and does not mutate the DataCenter.
func (dc *DataCenter) GetSiteNames() []site.SiteName {
	dc.mu.RLock()

	result := make([]site.SiteName, 0, len(dc.data))

	for siteName := range dc.data {
		result = append(result, siteName)
	}

	dc.mu.RUnlock()

	return result
}
