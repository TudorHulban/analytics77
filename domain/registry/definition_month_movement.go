package registry

import (
	"fmt"

	"github.com/tudorhulban/hxerrors"
)

func (r *Registry) ComputeMonthsBack(forCalendaristicMonth uint8) (uint8, error) {
	calendarMonth := int8(r.CalendarMonthCurrentNumber.Load())

	if forCalendaristicMonth == uint8(calendarMonth) {
		return 0, nil
	}

	registryCurrentSlot := r.CurrentSlot.Load()

	var result uint8

	if forCalendaristicMonth > uint8(calendarMonth) {
		for registryCurrentSlot > 0 {
			registryCurrentSlot--

			calendarMonth = DecrementMonth(int8(calendarMonth))

			result++

			if forCalendaristicMonth == uint8(calendarMonth) {
				return result, nil
			}
		}
	}

	return 0,
		hxerrors.ErrEntryNotFound{
			Key: fmt.Sprintf(
				"registry does not contain data for month %v",
				forCalendaristicMonth,
			),
		}
}
