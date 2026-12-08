package registry

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/tudorhulban/analytics77/domain"
	"github.com/tudorhulban/analytics77/domain/metrics"
)

// Export writes non-empty hourly buckets across active month slots
// in pipe-separated format:
// v2|<year>|<month>|<day>|<hour>|<records>|ips=a:1,b:2|asn=...|countries=...|cities=...|urls=...|os=...|browsers=...
func (r *Registry) Export(version string, w io.Writer) error {
	r.muAdvance.Lock() // or r.muAdvance.Lock() if muAdvance is a sync.Mutex
	defer r.muAdvance.Unlock()

	bw := bufio.NewWriter(w)

	now := time.Now()
	nowYear := now.Year()
	nowMonth := int(now.Month())

	regMonth := int(r.CalendarMonthCurrentNumber.Load())
	curSlot := int(r.CurrentSlot.Load())

	monthLagFromNow := (nowMonth - regMonth + 12) % 12
	nowTotalMonths := nowYear*12 + (nowMonth - 1)
	regCurTotalMonths := nowTotalMonths - monthLagFromNow

	for slot := 0; slot < len(r.Slots); slot++ {
		monthPtr := r.Slots[slot]
		if monthPtr == nil {
			continue
		}

		slotDelta := (curSlot - slot + len(r.Slots)) % len(r.Slots)
		slotTotalMonths := regCurTotalMonths - slotDelta

		year := slotTotalMonths / 12
		month := (slotTotalMonths % 12) + 1

		for day := 0; day < len(*monthPtr); day++ {
			for hour := 0; hour < len((*monthPtr)[day]); hour++ {
				bucket := &(*monthPtr)[day][hour]
				records := bucket.RecordsPerPeriod.Load()

				ips := formatMeta(
					&bucket.TopIPs,
					func(v string) string { return v },
				)
				asn := formatMeta(
					&bucket.TopASN,
					func(v string) string { return v },
				)
				countries := formatMeta(
					&bucket.TopCountries,
					func(v string) string { return v },
				)
				cities := formatMeta(
					&bucket.TopCities,
					func(v string) string { return v },
				)
				urls := formatMeta(
					&bucket.TopURLs,
					func(v string) string { return v },
				)
				osList := formatMeta(
					&bucket.TopOperatingSystems,
					func(v domain.OS) string { return strconv.FormatUint(uint64(v), 10) },
				)
				browsers := formatMeta(
					&bucket.TopBrowsers,
					func(v domain.Browser) string { return strconv.FormatUint(uint64(v), 10) },
				)

				if records == 0 && ips == "" && asn == "" && countries == "" &&
					cities == "" && urls == "" && osList == "" && browsers == "" {
					continue
				}

				_, errExport := fmt.Fprintf(
					bw,
					"%s|%d|%d|%d|%d|%d|ips=%s|asn=%s|countries=%s|cities=%s|urls=%s|os=%s|browsers=%s\n",

					version,
					year,
					month,
					day,
					hour,
					records,
					ips,
					asn,
					countries,
					cities,
					urls,
					osList,
					browsers,
				)
				if errExport != nil {
					return errExport
				}
			}
		}
	}

	return bw.Flush()
}

func formatMeta[T comparable](m *metrics.MetaActive[T], stringify func(T) string) string {
	if m == nil || m.IsZero() {
		return ""
	}

	var parts []string

	for ix := range m.Names {
		namePtr := m.Names[ix].Load()
		if namePtr == nil {
			continue
		}

		val := m.Values[ix].Load()
		if val == 0 && *namePtr == *new(T) {
			continue
		}

		parts = append(
			parts,
			fmt.Sprintf("%s:%d", stringify(*namePtr), val),
		)
	}

	return strings.Join(parts, ",")
}
