package registry

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/tudorhulban/analytics77/domain"
	"github.com/tudorhulban/analytics77/domain/metrics"
)

type metaEntry[T any] struct {
	name  T
	count uint32
}

type parsedBucket struct {
	ips       []metaEntry[string]
	asn       []metaEntry[string]
	countries []metaEntry[string]
	cities    []metaEntry[string]
	urls      []metaEntry[string]
	osList    []metaEntry[domain.OS]
	browsers  []metaEntry[domain.Browser]

	year    int
	month   int
	day     int
	hour    int
	records uint32
}

func (b parsedBucket) totalMonths() int {
	return b.year*12 + (b.month - 1)
}

// NewRegistryFromExport builds and populates a Registry from a pipe-separated backup stream.
func NewRegistryFromExport(r io.Reader) (*Registry, error) {
	scanner := bufio.NewScanner(r)
	// Raise buffer limit in case a single hourly bucket has many top entries.
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	var buckets []parsedBucket

	maxTotalMonths := 0
	maxMonth := 0
	hasMonth := false
	lineNum := 0

	for scanner.Scan() {
		lineNum++

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		b, err := parsePipeBucketLine(line, lineNum)
		if err != nil {
			return nil, err
		}

		tm := b.totalMonths()
		if !hasMonth || tm > maxTotalMonths {
			maxTotalMonths = tm
			maxMonth = b.month
			hasMonth = true
		}

		buckets = append(buckets, b)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan pipe backup: %w", err)
	}

	reg := NewRegistry(0) // or &Registry{}
	if !hasMonth {
		return reg, nil
	}

	numSlots := len(reg.Slots)
	curSlot := int(reg.CurrentSlot.Load())
	reg.CalendarMonthCurrentNumber.Store(int32(maxMonth))

	for _, b := range buckets {
		delta := maxTotalMonths - b.totalMonths()
		if delta < 0 || delta >= numSlots {
			// Skip or ignore entries outside the active 7-month window.
			continue
		}

		slotIdx := (curSlot - delta + numSlots) % numSlots

		monthPtr := reg.Slots[slotIdx]
		if monthPtr == nil {
			monthPtr = new(metrics.MonthActive)
			reg.Slots[slotIdx] = monthPtr
		}

		bucket := &(*monthPtr)[b.day][b.hour]
		bucket.RecordsPerPeriod.Store(b.records)

		applyMetaEntries(&bucket.TopIPs, b.ips)
		applyMetaEntries(&bucket.TopASN, b.asn)
		applyMetaEntries(&bucket.TopCountries, b.countries)
		applyMetaEntries(&bucket.TopCities, b.cities)
		applyMetaEntries(&bucket.TopURLs, b.urls)
		applyMetaEntries(&bucket.TopOperatingSystems, b.osList)
		applyMetaEntries(&bucket.TopBrowsers, b.browsers)
	}

	return reg, nil
}

func parsePipeBucketLine(line string, lineNum int) (parsedBucket, error) {
	// v2|<year>|<month>|<day>|<hour>|<records>|ips=...|asn=...|countries=...|cities=...|urls=...|os=...|browsers=...
	fields := strings.Split(line, "|")
	if len(fields) != 13 {
		return parsedBucket{}, fmt.Errorf("line %d: expected 13 pipe-separated fields, got %d", lineNum, len(fields))
	}

	version := fields[0]
	if version != "v2" {
		return parsedBucket{}, fmt.Errorf("line %d: unsupported version %q", lineNum, version)
	}

	year, err := strconv.Atoi(fields[1])
	if err != nil || year < 1970 || year > 9999 {
		return parsedBucket{}, fmt.Errorf("line %d: invalid year %q", lineNum, fields[1])
	}

	month, err := strconv.Atoi(fields[2])
	if err != nil || month < 1 || month > 12 {
		return parsedBucket{}, fmt.Errorf("line %d: invalid month %q", lineNum, fields[2])
	}

	day, err := strconv.Atoi(fields[3])
	if err != nil || day < 0 || day >= 31 {
		return parsedBucket{}, fmt.Errorf("line %d: invalid day %q", lineNum, fields[3])
	}

	hour, err := strconv.Atoi(fields[4])
	if err != nil || hour < 0 || hour >= 24 {
		return parsedBucket{}, fmt.Errorf("line %d: invalid hour %q", lineNum, fields[4])
	}

	records64, err := strconv.ParseUint(fields[5], 10, 32)
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: invalid records count %q: %w", lineNum, fields[5], err)
	}

	ips, err := parseMetaField(fields[6], "ips", func(s string) (string, error) { return s, nil })
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	asn, err := parseMetaField(fields[7], "asn", func(s string) (string, error) { return s, nil })
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	countries, err := parseMetaField(fields[8], "countries", func(s string) (string, error) { return s, nil })
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	cities, err := parseMetaField(fields[9], "cities", func(s string) (string, error) { return s, nil })
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	urls, err := parseMetaField(fields[10], "urls", func(s string) (string, error) { return s, nil })
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	osList, err := parseMetaField(fields[11], "os", parseOS)
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	browsers, err := parseMetaField(fields[12], "browsers", parseBrowser)
	if err != nil {
		return parsedBucket{}, fmt.Errorf("line %d: %w", lineNum, err)
	}

	return parsedBucket{
			year:      year,
			month:     month,
			day:       day,
			hour:      hour,
			records:   uint32(records64),
			ips:       ips,
			asn:       asn,
			countries: countries,
			cities:    cities,
			urls:      urls,
			osList:    osList,
			browsers:  browsers,
		},
		nil
}

func parseMetaField[T any](raw string, prefix string, parseVal func(string) (T, error)) ([]metaEntry[T], error) {
	wantPrefix := prefix + "="
	if !strings.HasPrefix(raw, wantPrefix) {
		return nil, fmt.Errorf("expected prefix %q, got %q", wantPrefix, raw)
	}

	rest := strings.TrimPrefix(raw, wantPrefix)
	if rest == "" {
		return nil, nil
	}

	items := strings.Split(rest, ",")
	out := make([]metaEntry[T], 0, len(items))

	for _, item := range items {
		// Split from the right on ':' so values containing ':' (if any) stay intact.
		colonIdx := strings.LastIndexByte(item, ':')
		if colonIdx <= 0 {
			return nil, fmt.Errorf("invalid %s entry %q", prefix, item)
		}

		nameStr := item[:colonIdx]
		countStr := item[colonIdx+1:]

		count64, err := strconv.ParseUint(countStr, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid count in %s entry %q: %w", prefix, item, err)
		}

		val, err := parseVal(nameStr)
		if err != nil {
			return nil, fmt.Errorf("invalid value in %s entry %q: %w", prefix, item, err)
		}

		out = append(out, metaEntry[T]{
			name:  val,
			count: uint32(count64),
		})
	}

	return out, nil
}

func applyMetaEntries[T comparable](m *metrics.MetaActive[T], entries []metaEntry[T]) {
	for _, e := range entries {
		m.Increment(e.name, e.count)
	}
}

func parseOS(s string) (domain.OS, error) {
	v, err := strconv.ParseUint(s, 10, 8)
	if err != nil {
		return 0,
			fmt.Errorf("invalid OS value %q: %w", s, err)
	}

	osVal := domain.OS(v)

	switch osVal {
	case domain.Windows, domain.MacOS, domain.Linux, domain.Android:
		return osVal, nil

	default:
		return 0,
			fmt.Errorf("unknown OS enum value %d", v)
	}
}

func parseBrowser(s string) (domain.Browser, error) {
	v, err := strconv.ParseUint(s, 10, 8)
	if err != nil {
		return 0,
			fmt.Errorf("invalid Browser value %q: %w", s, err)
	}

	bVal := domain.Browser(v)

	switch bVal {
	case domain.Chrome,
		domain.Safari,
		domain.Edge,
		domain.Firefox,
		domain.Opera,
		domain.Brave,
		domain.SamsungInternet:
		return bVal, nil

	default:
		return 0,
			fmt.Errorf("unknown Browser enum value %d", v)
	}
}
