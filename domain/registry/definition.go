package registry

import (
	"sync"
	"sync/atomic"

	"github.com/tudorhulban/analytics77/domain/metrics"
)

// Registry keeps info as per UTC times.
//
// UTC does not depend on DST dates.
type Registry struct {
	Slots [7]*metrics.MonthActive

	CurrentSlot                atomic.Int32
	CalendarMonthCurrentNumber atomic.Int32

	muAdvance sync.Mutex
}

// NewRegistry initial slots:
//
// Slots[0] = current month
//
// Slots[1] = 1 month back
//
// Slots[2] = 2 months back
//
// Slots[3] = 3 months back
//
// Slots[4] = 4 months back
//
// Slots[5] = 5 months back
//
// Slots[6] = 6 months back
func NewRegistry(inMonth int8) *Registry {
	var month int32

	if inMonth < 1 {
		month = 1
	} else if inMonth > 12 {
		month = 12
	} else {
		month = int32(inMonth)
	}

	result := Registry{}
	result.CalendarMonthCurrentNumber.Store(month)

	for ix := range result.Slots {
		result.Slots[ix] = &metrics.MonthActive{}
	}

	return &result
}

func (r *Registry) zeroSlot(slotNo int32) {
	slot := r.Slots[slotNo]

	for day := range int8(31) {
		for hour := range int8(24) {
			m := &slot[day][hour]
			m.RecordsPerPeriod.Store(0)

			m.TopIPs.Reset()
			m.TopASN.Reset()
			m.TopCountries.Reset()
			m.TopCities.Reset()
			m.TopURLs.Reset()
			m.TopOperatingSystems.Reset()
			m.TopBrowsers.Reset()
		}
	}
}

// CurrentMonth returns the active buffer for the current month.
// Callers must not cache the returned pointer beyond a single logical
// operation — always re-call CurrentMonth() for the next one.
func (r *Registry) GetActiveSlot() *metrics.MonthActive {
	return r.Slots[r.CurrentSlot.Load()]
}

// PreviousMonth returns the active buffer for the previous month.
// Same caching rule as CurrentMonth.
func (r *Registry) GetPreviousSlot() *metrics.MonthActive {
	prev := (r.CurrentSlot.Load() + int32(len(r.Slots)) - 1) % int32(len(r.Slots))

	return r.Slots[prev]
}

func (*Registry) ForEachMetric(slot *metrics.MonthActive, fn func(day int8, hour int8, m *metrics.MetricActive)) {
	for day := range int8(31) {
		for hour := range int8(24) {
			metric := (*slot).GetMetric(day, hour)

			fn(day, hour, metric)
		}
	}
}
