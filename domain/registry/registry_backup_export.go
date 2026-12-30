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

// Backup line layout (one line per non-empty hourly bucket):
//
//	site-name|IANA location|v3|<year>|<month>|<day>|<hour>|<records>|ips=a:1,b:2|asn=...|countries=...|cities=...|urls=u1:1<TAB>u2:1|os=...|browsers=...
//
// Fields are separated by '|' and entries by ','.
// The urls field is the one exception: its entries are separated by TAB, because commas are common in
// URL query strings.
//
// Export rejects keys that contain the separators of their field (or CR/LF)
// instead of writing a backup that cannot be imported. Keys may contain ':'
// (the count is read after the last ':').
//
// day and hour are zero-based, matching the registry arrays.

// Export writes non-empty hourly buckets across active month slots.
// See the layout comment above for the line format.
func (r *Registry) Export(siteName, version string, w io.Writer) error {
	r.muAdvance.Lock()
	defer r.muAdvance.Unlock()

	bw := bufio.NewWriter(w)

	now := time.Now().UTC()
	nowTotalMonths := now.Year()*12 + int(now.Month()) - 1

	regMonth := int(r.CalendarMonthCurrentNumber.Load())
	curSlot := int(r.CurrentSlot.Load())
	numSlots := len(r.Slots)

	monthLagFromNow := (int(now.Month()) - regMonth + 12) % 12
	regCurTotalMonths := nowTotalMonths - monthLagFromNow

	// Reused for every line: no per-bucket allocations.
	buf := make([]byte, 0, 1024)

	for slot, monthPtr := range r.Slots {
		if monthPtr == nil {
			continue
		}

		slotDelta := (curSlot - slot + numSlots) % numSlots
		slotTotalMonths := regCurTotalMonths - slotDelta

		year := slotTotalMonths / 12
		month := slotTotalMonths%12 + 1

		for day := range len(*monthPtr) {
			for hour := range len((*monthPtr)[day]) {
				bucket := &(*monthPtr)[day][hour]
				if bucket.IsZero() {
					continue
				}

				buf = buf[:0]

				if len(siteName) > 0 {
					buf = append(buf, siteName...)
					buf = append(buf, domain.FieldSeparator...)
				}

				buf = append(buf, version...)
				buf = appendIntField(buf, year)
				buf = appendIntField(buf, month)
				buf = appendIntField(buf, day)
				buf = appendIntField(buf, hour)

				buf = append(buf, domain.FieldSeparator...)
				buf = strconv.AppendUint(buf, uint64(bucket.RecordsPerPeriod.Load()), 10)

				var errMeta error

				buf, errMeta = appendBucketMeta(buf, bucket)
				if errMeta != nil {
					return fmt.Errorf(
						"export %04d-%02d day %d hour %d: %w",

						year,
						month,
						day,
						hour,
						errMeta,
					)
				}

				buf = append(buf, '\n')

				if _, errWrite := bw.Write(buf); errWrite != nil {
					return errWrite
				}
			}
		}
	}

	return bw.Flush()
}

// appendMetaField appends "|name=key:count<sep>key:count...".
//
// Empty-string and zero-value keys are valid and exported; slots that were
// never filled have a nil name pointer and are skipped.
func appendMetaField[T comparable](dst []byte, name, sep string, m *metrics.MetaActive[T], appendKey func([]byte, T) ([]byte, error)) ([]byte, error) {
	dst = append(dst, domain.FieldSeparator...)
	dst = append(dst, name...)
	dst = append(dst, '=')

	first := true

	for ix := range m.Names {
		namePtr := m.Names[ix].Load()
		if namePtr == nil {
			continue
		}

		if !first {
			dst = append(dst, sep...)
		}

		first = false

		var err error

		if dst, err = appendKey(dst, *namePtr); err != nil {
			return dst, fmt.Errorf("field %s: %w", name, err)
		}

		dst = append(dst, ':')
		dst = strconv.AppendUint(dst, uint64(m.Values[ix].Load()), 10)
	}

	return dst, nil
}

func appendCheckedKey(dst []byte, s, reserved string) ([]byte, error) {
	if strings.ContainsAny(s, reserved) {
		return dst, fmt.Errorf("%w: %q", ErrReservedChar, s)
	}

	return append(dst, s...), nil
}

func appendStringKey(dst []byte, s string) ([]byte, error) {
	return appendCheckedKey(
		dst,
		strings.NewReplacer(",", "", "|", "").Replace(s),
		reservedChars,
	)
}

func appendURLKey(dst []byte, s string) ([]byte, error) {
	return appendCheckedKey(dst, s, reservedURLChars)
}

type unsignedEnum interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

func appendEnumKey[T unsignedEnum](dst []byte, v T) ([]byte, error) {
	return strconv.AppendUint(dst, uint64(v), 10), nil
}

func appendBucketMeta(dst []byte, b *metrics.MetricActive) ([]byte, error) {
	var err error

	if dst, err = appendMetaField(dst, "ips", entrySep, &b.TopIPs, appendStringKey); err != nil {
		return dst, err
	}

	if dst, err = appendMetaField(dst, "asn", entrySep, &b.TopASN, appendStringKey); err != nil {
		return dst, err
	}

	if dst, err = appendMetaField(dst, "countries", entrySep, &b.TopCountries, appendStringKey); err != nil {
		return dst, err
	}

	if dst, err = appendMetaField(dst, "cities", entrySep, &b.TopCities, appendStringKey); err != nil {
		return dst, err
	}

	if dst, err = appendMetaField(dst, "urls", urlEntrySep, &b.TopURLs, appendURLKey); err != nil {
		return dst, err
	}

	if dst, err = appendMetaField(dst, "os", entrySep, &b.TopOperatingSystems, appendEnumKey[domain.OS]); err != nil {
		return dst, err
	}

	return appendMetaField(
		dst,
		"browsers",
		entrySep,
		&b.TopBrowsers,
		appendEnumKey[domain.Browser],
	)
}

func appendIntField(dst []byte, v int) []byte {
	dst = append(dst, domain.FieldSeparator...)

	return strconv.AppendInt(dst, int64(v), 10)
}
