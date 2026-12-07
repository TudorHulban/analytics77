package sanalytics

import "github.com/tudorhulban/analytics77/infra/datacenter"

// ServiceAnalytics translates registry data to commercial info.
type ServiceAnalytics struct {
	datacenter *datacenter.DataCenter
}

// registry is fed during add events.
// methods, info per site / registry:
// top IPs
// top ASNs
// top Countries
// top Cities
// top URLs
// top OSs
// top browsers
