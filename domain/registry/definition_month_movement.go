package registry

import (
	"fmt"

	"github.com/tudorhulban/hxerrors"
)

func (r *Registry) ComputeMonthsBack(forCalendaristicMonth uint8) (uint8, error) {
	calendarMonth := int8(r.CalendarMonthCurrentNumber.Load()) //nolint:gosec

	if forCalendaristicMonth == uint8(calendarMonth) { //nolint:gosec
		return 0, nil
	}

	registryCurrentSlot := r.CurrentSlot.Load()

	var result uint8

	if forCalendaristicMonth > uint8(calendarMonth) { //nolint:gosec
		for registryCurrentSlot > 0 {
			registryCurrentSlot--

			calendarMonth = DecrementMonth(calendarMonth)

			result++

			if forCalendaristicMonth == uint8(calendarMonth) { //nolint:gosec
				return result, nil
			}
		}
	}

	return 0,
		hxerrors.ErrEntryNotFound{
			Key: fmt.Sprintf(
				"registry does not contain slot for month %v",
				forCalendaristicMonth,
			),
		}
}
