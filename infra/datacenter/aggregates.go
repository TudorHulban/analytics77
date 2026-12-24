package datacenter

import (
	"fmt"

	"github.com/tudorhulban/analytics77/domain/registry"
	"github.com/tudorhulban/analytics77/domain/site"
)

func (dc *DataCenter) CurrentMonthAggregateTopNForHour(day, hour int8, sites ...site.SiteName) ([]*registry.AggregatedTopN, error) {
	if len(sites) == 0 {
		return nil, registry.ErrInvalidInput
	}

	result := make([]*registry.AggregatedTopN, 0)

	for _, item := range sites {
		if siteRegistry, exists := dc.GetRegistry(item); exists {
			aggregate, errAgg := siteRegistry.CurrentMonthAggregateTopNForHour(day, hour)
			if errAgg != nil {
				return nil,
					fmt.Errorf(
						"error for site: %q : %w",
						item,
						errAgg,
					)
			}

			result = append(result, aggregate)
		}
	}

	return result, nil
}

func (dc *DataCenter) CurrentMonthAggregateTopN(sites ...site.SiteName) ([]*registry.AggregatedTopN, error) {
	if len(sites) == 0 {
		return nil, registry.ErrInvalidInput
	}

	result := make([]*registry.AggregatedTopN, 0)

	for _, item := range sites {
		if siteRegistry, exists := dc.GetRegistry(item); exists {
			aggregate := siteRegistry.CurrentMonthAggregateTopN()

			if aggregate != nil {
				result = append(result, aggregate)
			}
		}
	}

	return result, nil
}
