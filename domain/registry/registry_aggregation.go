package registry

import "github.com/tudorhulban/analytics77/domain/metrics"

func (*Registry) aggregateHour(fromMetric *metrics.MetricActive) *AggregatedTopN {
	var result AggregatedTopN

	if (*fromMetric).GetRecordsPerPeriod() == 0 {
		return &result
	}

	(*fromMetric).GetTopIPs().DeepCopyInto(&result.IPs)
	(*fromMetric).GetTopASNs().DeepCopyInto(&result.ASN)
	(*fromMetric).GetTopCountries().DeepCopyInto(&result.Countries)
	(*fromMetric).GetTopCities().DeepCopyInto(&result.Cities)
	(*fromMetric).GetTopURLs().DeepCopyInto(&result.URL)

	(*fromMetric).GetTopOperatingSystems().DeepCopyInto(&result.OS)
	(*fromMetric).GetTopBrowsers().DeepCopyInto(&result.Browsers)

	return &result
}

func (r *Registry) CurrentMonthAggregateTopNForHour(day, hour int8) (*AggregatedTopN, error) {
	if day < 0 || day >= 31 || hour < 0 || hour >= 24 {
		return nil,
			ErrInvalidInput
	}

	currentMonth := r.GetActiveSlot()

	return r.aggregateHour((*currentMonth).GetMetric(day, hour)), nil
}

func (r *Registry) PreviousMonthAggregateTopNForHour(day, hour int8) (*AggregatedTopN, error) {
	if day < 0 || day >= 31 || hour < 0 || hour >= 24 {
		return nil,
			ErrInvalidInput
	}

	previousMonth := r.GetPreviousSlot()

	return r.aggregateHour((*previousMonth).GetMetric(day, hour)), nil
}

func (*Registry) mergeHourInto(from *metrics.MetricActive, dst *AggregatedTopN) {
	if from.GetRecordsPerPeriod() == 0 {
		return
	}

	dst.IPs.MergeFrom(from.GetTopIPs())
	dst.ASN.MergeFrom(from.GetTopASNs())
	dst.Countries.MergeFrom(from.GetTopCountries())
	dst.Cities.MergeFrom(from.GetTopCities())
	dst.URL.MergeFrom(from.GetTopURLs())

	dst.OS.MergeFrom(from.GetTopOperatingSystems())
	dst.Browsers.MergeFrom(from.GetTopBrowsers())
}

func (r *Registry) PreviousMonthAggregateTopNForDay(day int8) (*AggregatedTopN, error) {
	if day < 0 || day >= 31 {
		return nil,
			ErrInvalidInput
	}

	var result AggregatedTopN

	previousSlot := r.GetPreviousSlot()

	for hour := range int8(24) {
		r.mergeHourInto((*previousSlot).GetMetric(day, hour), &result)
	}

	return &result, nil
}

// PreviousMonthAggregateTopN aggregates Top‑N metrics
// across the entire previous month.
// It traverses every hour of the previous month
// and merges its Top‑N counters into a single cumulative Top‑N structure.
// It accumulates all Top‑N metrics across the entire previous month.
func (r *Registry) PreviousMonthAggregateTopN() *AggregatedTopN {
	var result AggregatedTopN

	r.PreviousMonthForEach(
		func(_, _ int8, m *metrics.MetricActive) {
			r.mergeHourInto(m, &result)
		},
	)

	return &result
}

func (r *Registry) CurrentMonthAggregateTopNForDay(day int8) (*AggregatedTopN, error) {
	if day < 0 || day >= 31 {
		return nil,
			ErrInvalidInput
	}

	var result AggregatedTopN

	currentSlot := r.GetActiveSlot()

	for hour := range int8(24) {
		r.mergeHourInto((*currentSlot).GetMetric(day, hour), &result)
	}

	return &result, nil
}

func (r *Registry) CurrentMonthAggregateTopN() *AggregatedTopN {
	var result AggregatedTopN

	r.CurrentMonthForEach(
		func(_, _ int8, m *metrics.MetricActive) {
			r.mergeHourInto(m, &result)
		},
	)

	return &result
}

func (r *Registry) HistoryAggregateTopNForDay(month MonthsBack, day int8) (*AggregatedTopN, error) {
	if month >= 6 || day < 0 || day >= 31 {
		return nil, ErrInvalidInput
	}

	var result AggregatedTopN

	slotHistory, errHistory := r.GetHistorySlot(month)
	if errHistory != nil {
		return nil,
			errHistory
	}

	for hour := range int8(24) {
		m := slotHistory.GetMetric(day, hour)

		if m.GetRecordsPerPeriod() == 0 {
			continue
		}

		result.IPs.MergeFrom(m.GetTopIPs())
		result.ASN.MergeFrom(m.GetTopASNs())
		result.Countries.MergeFrom(m.GetTopCountries())
		result.Cities.MergeFrom(m.GetTopCities())
		result.URL.MergeFrom(m.GetTopURLs())
		result.OS.MergeFrom(m.GetTopOperatingSystems())
		result.Browsers.MergeFrom(m.GetTopBrowsers())
	}

	return &result, nil
}

func (r *Registry) HistoryAggregateTopNForMonth(month MonthsBack) (*AggregatedTopN, error) {
	if month >= 6 {
		return nil,
			ErrInvalidInput
	}

	var result AggregatedTopN

	slotHistory, errHistory := r.GetHistorySlot(month)
	if errHistory != nil {
		return nil,
			errHistory
	}

	for day := range int8(31) {
		for hour := range int8(24) {
			r.mergeHourInto((*slotHistory).GetMetric(day, hour), &result)
		}
	}

	return &result, nil
}

func (r *Registry) HistoryAggregateTopNForHour(month MonthsBack, day, hour int8) (*AggregatedTopN, error) {
	if month >= 6 || day < 0 || day >= 31 || hour < 0 || hour >= 24 {
		return nil,
			ErrInvalidInput
	}

	var result AggregatedTopN

	slotHistory, errHistory := r.GetHistorySlot(month)
	if errHistory != nil {
		return nil,
			errHistory
	}

	fromMetric := (*slotHistory).GetMetric(day, hour)

	if (*fromMetric).GetRecordsPerPeriod() == 0 {
		return &result, nil
	}

	(*fromMetric).GetTopIPs().DeepCopyInto(&result.IPs)
	(*fromMetric).GetTopASNs().DeepCopyInto(&result.ASN)
	(*fromMetric).GetTopCountries().DeepCopyInto(&result.Countries)
	(*fromMetric).GetTopCities().DeepCopyInto(&result.Cities)
	(*fromMetric).GetTopURLs().DeepCopyInto(&result.URL)

	(*fromMetric).GetTopOperatingSystems().DeepCopyInto(&result.OS)
	(*fromMetric).GetTopBrowsers().DeepCopyInto(&result.Browsers)

	return &result, nil
}

func (r *Registry) HistoryAggregateTopN() *AggregatedTopN {
	var result AggregatedTopN

	// iterate all history months (0 = previous, 1 = two months ago, ...)
	for months := range uint8(len(r.Slots) - 1) {
		slot, errGetHistorySlot := r.GetHistorySlot(MonthsBack(months))
		if errGetHistorySlot != nil {
			continue
		}

		// reuse the existing aggregator for a single month
		r.MonthForEach(slot,
			func(_, _ int8, m *metrics.MetricActive) {
				r.mergeHourInto(m, &result)
			},
		)
	}

	return &result
}
