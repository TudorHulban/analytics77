package sanalytics

import (
	"github.com/tudorhulban/analytics77/domain/registry"
	"github.com/tudorhulban/analytics77/domain/site"
	"github.com/tudorhulban/analytics77/infra/datacenter"
	"github.com/tudorhulban/hxerrors"
	"github.com/tudorhulban/hxhelpers"
)

// ServiceAnalytics translates registry data to commercial info.
type ServiceAnalytics struct {
	datacenter *datacenter.DataCenter
}

type PiersNewServiceAnalytics struct {
	Datacenter *datacenter.DataCenter
}

func NewServiceAnalytics(piers *PiersNewServiceAnalytics) (*ServiceAnalytics, error) {
	// TODO: add piers validation

	return &ServiceAnalytics{
			datacenter: piers.Datacenter,
		},
		nil
}

// registry is fed during add events.
// methods, info per site / registry per month / day / hour:
// top IPs
// top ASNs
// top Countries
// top Cities
// top URLs
// top OSs
// top browsers

func (s *ServiceAnalytics) TopNForMonth(forSite site.SiteName, forCalendaristicMonth uint8) (*registry.AggregatedTopN, error) {
	if len(forSite) == 0 {
		return nil,
			hxerrors.ErrNilInput{
				InputName: "forSite",
			}
	}

	if forCalendaristicMonth == 0 {
		return nil,
			hxerrors.ErrNilInput{
				InputName: "calendaristicMonth",
			}
	}

	siteRegistry, exists := s.datacenter.GetRegistry(forSite)
	if !exists {
		return nil,
			hxerrors.ErrEntryNotFound{
				Key: hxhelpers.Sprintf(
					"registry not found for site %s",
					string(forSite),
				),
			}
	}

	monthsBack, errCompute := siteRegistry.ComputeMonthsBack(forCalendaristicMonth)
	if errCompute != nil {
		return nil, errCompute
	}

	switch monthsBack {
	case 0:
		return siteRegistry.CurrentMonthAggregateTopN(),
			nil

	case 1:
		return siteRegistry.PreviousMonthAggregateTopN(),
			nil
	}

	return nil, nil
}
