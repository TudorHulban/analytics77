package metrics

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

func (m *MetaActive[T]) String() string {
	var b strings.Builder

	mask := m.occupied.Load()

	for ix := range 7 {
		if (mask & (1 << ix)) == 0 {
			continue
		}

		if ptr := m.Names[ix].Load(); ptr != nil {
			fmt.Fprintf(
				&b,
				"%v:%d\n",

				*ptr,
				m.Values[ix].Load(),
			)
		}
	}

	return b.String()
}

func (m *MetaActive[T]) AsMetrics() []Metric {
	if m == nil {
		return nil
	}

	mask := m.occupied.Load() & 0b0111_1111
	if mask == 0 {
		return nil
	}

	out := make([]Metric, 0, bits.OnesCount32(mask))

	for ix := range 7 {
		if mask&(1<<ix) == 0 {
			continue
		}

		namePtr := m.Names[ix].Load()
		if namePtr == nil {
			continue
		}

		out = append(
			out,
			Metric{
				Name:  fmt.Sprint(*namePtr),
				Value: strconv.FormatUint(uint64(m.Values[ix].Load()), 10),
			},
		)
	}

	return out
}
