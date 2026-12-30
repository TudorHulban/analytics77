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

func parseString(s string) (string, error) {
	return s, nil
}

// parseMetaField parses "prefix=key:count<sep>key:count...".
// The count is taken after the LAST ':' so keys may contain ':'.
// An empty key (":5") is valid; an empty entry is not.
func parseMetaField[T any](raw string, prefix, sep string, parseVal func(string) (T, error)) ([]metaEntry[T], error) {
	if len(raw) <= len(prefix) || raw[:len(prefix)] != prefix || raw[len(prefix)] != '=' {
		return nil,
			fmt.Errorf(
				"expected prefix %q, got %q",

				prefix+"=",
				raw,
			)
	}

	rest := raw[len(prefix)+1:]
	if rest == "" {
		return nil, nil
	}

	out := make([]metaEntry[T], 0, strings.Count(rest, sep)+1)

	for more := true; more; {
		var item string

		item, rest, more = strings.Cut(rest, sep)

		colonIdx := strings.LastIndexByte(item, ':')
		if colonIdx < 0 {
			return nil,
				fmt.Errorf("invalid %s entry %q", prefix, item)
		}

		count64, err := strconv.ParseUint(item[colonIdx+1:], 10, 32)
		if err != nil {
			return nil,
				fmt.Errorf("invalid count in %s entry %q: %w", prefix, item, err)
		}

		val, err := parseVal(item[:colonIdx])
		if err != nil {
			return nil,
				fmt.Errorf(
					"invalid value in %s entry %q: %w",

					prefix,
					item,
					err,
				)
		}

		out = append(
			out,
			metaEntry[T]{
				name:  val,
				count: uint32(count64),
			},
		)
	}

	return out, nil
}

func parseBucketLine(siteName, version, line string, lineNum int) (parsedBucket, error) {
	fields := strings.Split(line, domain.FieldSeparator)

	offset := 0
	if siteName != "" {
		offset = 1
	}

	expectedFields := bucketFieldCount + offset
	if len(fields) != expectedFields {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: expected %d pipe-separated fields, got %d",
				lineNum,
				expectedFields,
				len(fields),
			)
	}

	if siteName != "" {
		if fields[0] != siteName {
			return parsedBucket{},
				fmt.Errorf(
					"line %d: unsupported siteName %q",
					lineNum,
					fields[0],
				)
		}
	}

	if fields[offset] != version {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: unsupported version %q",
				lineNum,
				fields[offset],
			)
	}

	year, err := strconv.Atoi(fields[offset+1])
	if err != nil || year < 1970 || year > 9999 {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: invalid year %q",
				lineNum,
				fields[offset+1],
			)
	}

	month, err := strconv.Atoi(fields[offset+2])
	if err != nil || month < 1 || month > 12 {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: invalid month %q",
				lineNum,
				fields[offset+2],
			)
	}

	day, err := strconv.Atoi(fields[offset+3])
	if err != nil || day < 0 || day >= 31 {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: invalid day %q",
				lineNum,
				fields[offset+3],
			)
	}

	hour, err := strconv.Atoi(fields[offset+4])
	if err != nil || hour < 0 || hour >= 24 {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: invalid hour %q",
				lineNum,
				fields[offset+4],
			)
	}

	records64, err := strconv.ParseUint(fields[offset+5], 10, 32)
	if err != nil {
		return parsedBucket{},
			fmt.Errorf(
				"line %d: invalid records count %q: %w",
				lineNum,
				fields[offset+5],
				err,
			)
	}

	b := parsedBucket{
		year:    year,
		month:   month,
		day:     day,
		hour:    hour,
		records: uint32(records64),
	}

	if b.ips, err = parseMetaField(fields[offset+6], "ips", entrySep, parseString); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	if b.asn, err = parseMetaField(fields[offset+7], "asn", entrySep, parseString); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	if b.countries, err = parseMetaField(fields[offset+8], "countries", entrySep, parseString); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	if b.cities, err = parseMetaField(fields[offset+9], "cities", entrySep, parseString); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	if b.urls, err = parseMetaField(fields[offset+10], "urls", urlEntrySep, parseString); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	if b.osList, err = parseMetaField(fields[offset+11], "os", entrySep, parseOS); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	if b.browsers, err = parseMetaField(fields[offset+12], "browsers", entrySep, parseBrowser); err != nil {
		return parsedBucket{},
			fmt.Errorf("line %d: %w", lineNum, err)
	}

	return b, nil
}

type ParamsNewRegistryFromExport struct {
	SiteName string
	Version  string
}

// NewRegistryFromExport builds and populates a Registry from a backup stream
// written by Export. See the layout comment in registry_backup_export.go.
func NewRegistryFromExport(params *ParamsNewRegistryFromExport, r io.Reader) (*Registry, error) {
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

		line := scanner.Text() // scanner already strips "\n" and "\r\n"
		if line == "" {
			continue
		}

		b, err := parseBucketLine(params.SiteName, params.Version, line, lineNum)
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
		return nil, fmt.Errorf("scan backup: %w", err)
	}

	reg := NewRegistry(0)
	if !hasMonth {
		return reg, nil
	}

	numSlots := len(reg.Slots)
	curSlot := int(reg.CurrentSlot.Load())
	reg.CalendarMonthCurrentNumber.Store(int32(maxMonth))

	for _, b := range buckets {
		delta := maxTotalMonths - b.totalMonths()
		if delta < 0 || delta >= numSlots {
			// Outside the active window.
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

func applyMetaEntries[T comparable](m *metrics.MetaActive[T], entries []metaEntry[T]) {
	for _, e := range entries {
		m.Increment(e.name, e.count)
	}
}

func parseOS(s string) (domain.OS, error) {
	value, errParse := strconv.ParseUint(s, 10, 8)
	if errParse != nil {
		return 0,
			fmt.Errorf(
				"invalid OS value %q: %w",

				s,
				errParse,
			)
	}

	valueOS := domain.OS(value)

	switch valueOS {
	case 0:
		return 0, nil

	case domain.Windows, domain.MacOS, domain.Linux, domain.Android, domain.IOS:
		return valueOS, nil

	default:
		return 0,
			fmt.Errorf(
				"unknown OS enum value %d",
				value,
			)
	}
}

func parseBrowser(s string) (domain.Browser, error) {
	value, errParse := strconv.ParseUint(s, 10, 8)
	if errParse != nil {
		return 0,
			fmt.Errorf(
				"invalid Browser value %q: %w",

				s,
				errParse,
			)
	}

	valueBrowser := domain.Browser(value)

	switch valueBrowser {
	case 0:
		return 0, nil

	case domain.Chrome,
		domain.Safari,
		domain.Edge,
		domain.Firefox,
		domain.Opera,
		domain.Brave,
		domain.SamsungInternet:
		return valueBrowser, nil

	default:
		return 0,
			fmt.Errorf("unknown Browser enum value %d", value)
	}
}
