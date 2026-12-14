package registry

import "github.com/tudorhulban/analytics77/domain/metrics"

func (r *Registry) CurrentMonthTotalRecords() uint32 {
	var result uint32

	currentSlot := r.GetActiveSlot()

	for day := range int8(31) {
		for hour := range int8(24) {
			result = result + (*currentSlot).GetMetric(day, hour).GetRecordsPerPeriod()
		}
	}

	return result
}

func (r *Registry) CurrentMonthTotalRecordsForDay(day int8) uint32 {
	var result uint32

	if day < 0 || day >= 31 {
		return result
	}

	currentSlot := r.GetActiveSlot()

	for hour := range int8(24) {
		m := (*currentSlot).GetMetric(day, hour)

		result = result + (*m).GetRecordsPerPeriod()
	}

	return result
}

func (r *Registry) PreviousMonthTotalRecords() uint32 {
	var result uint32

	previousMonth := r.GetPreviousSlot()

	for day := range int8(31) {
		for hour := range int8(24) {
			result = result + (*previousMonth).GetMetric(day, hour).GetRecordsPerPeriod()
		}
	}

	return result
}

func (r *Registry) PreviousMonthTotalRecordsForDay(day int8) uint32 {
	if day < 0 || day >= 31 {
		return 0
	}

	previousSlot := r.GetPreviousSlot()

	var result uint32

	r.ForEachMetric(
		previousSlot,
		func(d int8, h int8, m *metrics.MetricActive) {
			if d == day {
				result = result + (*m).GetRecordsPerPeriod()
			}
		},
	)

	return result
}

func (r *Registry) HistoryTotalRecords() uint32 {
	var result uint32

	for months := range uint8(len(r.Slots) - 1) {
		slot, errGetHistorySlot := r.GetHistorySlot(MonthsBack(months))
		if errGetHistorySlot != nil {
			continue
		}

		for day := range int8(31) {
			for hour := range int8(24) {
				result = result + (*slot).GetMetric(day, hour).GetRecordsPerPeriod()
			}
		}
	}

	return result
}

// HistoryTotalRecordsForMonth returns the total RecordsPerPeriod for the
// logical history month specified by `monthsBack` (0..5). The function resolves
// the corresponding physical slot via GetHistorySlot and sums only archived
// metrics. The current slot is never included.
func (r *Registry) HistoryTotalRecordsForMonth(monthsBack MonthsBack) uint32 {
	if monthsBack >= 6 {
		return 0
	}

	slot, errGetHistorySlot := r.GetHistorySlot(monthsBack)
	if errGetHistorySlot != nil {
		return 0
	}

	var result uint32

	for day := int8(0); day < 31; day++ {
		for hour := int8(0); hour < 24; hour++ {
			result = result + slot.GetMetric(day, hour).GetRecordsPerPeriod()
		}
	}

	return result
}

func (r *Registry) HistoryTotalRecordsForDay(monthsBack MonthsBack, day int8) uint32 {
	if monthsBack >= 6 || day < 0 || day >= 31 {
		return 0
	}

	slot, errGetHistorySlot := r.GetHistorySlot(monthsBack)
	if errGetHistorySlot != nil {
		return 0
	}

	var result uint32

	for hour := range int8(24) {
		result = result + slot.GetMetric(day, hour).GetRecordsPerPeriod()
	}

	return result
}

func (r *Registry) HistoryTotalRecordsForHour(monthsBack MonthsBack, day, hour int8) uint32 {
	if monthsBack >= 6 || day < 0 || day >= 31 || hour < 0 || hour >= 24 {
		return 0
	}

	slot, errGetHistorySlot := r.GetHistorySlot(monthsBack)
	if errGetHistorySlot != nil {
		return 0
	}

	return slot.GetMetric(day, hour).GetRecordsPerPeriod()
}
