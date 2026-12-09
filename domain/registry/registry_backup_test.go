package registry

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/domain/metrics"
)

const (
	backupVersion = "v3"

	link1 = "https://www.vola.ro/search_results?from=CITY:IAS&to=CITY:LCA&flex=1&funit=any&fdmin=5&fdmax=7&ad=2&cc=ECONOMY&cabin=0&checked=0"
	link2 = "https://www.vola.ro/search_results?from=CITY:BUC&to=CITY:LCA&flex=1&funit=any&fdmin=5&fdmax=7&ad=2&cc=ECONOMY&cabin=0&checked=0"
	link3 = "https://www.vola.ro/search_results?ids=1,2&x=3"
)

// fieldsLine joins fields the way Export does.
func fieldsLine(fields ...string) string { return strings.Join(fields, fieldSep) }

// entries joins ','-separated meta entries; urlEntries joins urls entries.
func entries(items ...string) string    { return strings.Join(items, entrySep) }
func urlEntries(items ...string) string { return strings.Join(items, urlEntrySep) }

func TestRegistry_ExportAndImport(t *testing.T) {
	registry := NewRegistry(0) // replace with your constructor or &Registry{...}

	// Slot A (initial previous slot)
	slotA := registry.GetPreviousSlot()
	slotA[0][0].RecordsPerPeriod.Store(1)
	slotA[0][0].TopIPs.Increment("1.1.1.1", 3)
	slotA[0][0].TopCountries.Increment("RO", 2)
	slotA[0][0].TopURLs.Increment(link1, 1)
	slotA[0][0].TopURLs.Increment(link2, 1)
	slotA[0][0].TopURLs.Increment(link3, 1)

	slotA[5][12].RecordsPerPeriod.Store(1)
	slotA[5][12].TopIPs.Increment("1.1.1.1", 7)
	slotA[5][12].TopIPs.Increment("8.8.8.8", 4)
	slotA[5][12].TopCountries.Increment("US", 5)

	// Slot B (initial active slot)
	slotB := registry.GetActiveSlot()
	slotB[8][2].RecordsPerPeriod.Store(4)

	// Advance so a 3rd slot becomes active while slotB becomes previous and slotA stays older
	registry.Advance()

	slotC := registry.GetActiveSlot()
	slotC[1][14].RecordsPerPeriod.Store(9)
	slotC[1][14].TopIPs.Increment("9.9.9.9", 6)
	slotC[1][14].TopCountries.Increment("DE", 3)

	var buf bytes.Buffer

	require.NoError(t,
		registry.Export(backupVersion, &buf),
		"Export failed",
	)

	raw := strings.TrimSpace(buf.String())
	require.NotEmpty(t,
		raw,
		"expected non-empty backup output",
	)

	lines := strings.Split(raw, "\n")
	require.Len(t,
		lines,
		4,

		"expected 4 bucket lines across 3 slots, got %d:\n%s",
		len(lines),
		buf.String(),
	)

	gotByKey := make(map[string]string, len(lines))
	monthsSeen := make(map[string]struct{})

	for _, line := range lines {
		parts := strings.SplitN(line, "|", 6)

		require.GreaterOrEqual(t,
			len(parts),
			6,

			"malformed line: %q",
			line,
		)

		key := strings.Join(parts[:5], "|") // v2|<year>|<month>|<day>|<hour>
		gotByKey[key] = line

		monthsSeen[parts[1]+"-"+parts[2]] = struct{}{}
	}

	require.Len(t,
		monthsSeen,
		3,

		"expected 3 distinct year-month pairs across filled slots, got %d (%v)",
		len(monthsSeen),
		monthsSeen,
	)

	now := time.Now()
	nowYear := now.Year()
	nowMonth := int(now.Month())

	regMonth := int(registry.CalendarMonthCurrentNumber.Load())
	curSlot := int(registry.CurrentSlot.Load())
	numSlots := len(registry.Slots)

	monthLagFromNow := (nowMonth - regMonth + 12) % 12
	nowTotalMonths := nowYear*12 + (nowMonth - 1)
	regCurTotalMonths := nowTotalMonths - monthLagFromNow

	ymFor := func(target *metrics.MonthActive) string {
		for ix, ptr := range registry.Slots {
			if ptr == target {
				slotDelta := (curSlot - ix + numSlots) % numSlots
				slotTotalMonths := regCurTotalMonths - slotDelta

				year := slotTotalMonths / 12
				month := (slotTotalMonths % 12) + 1

				return fmt.Sprintf("%d|%d", year, month)
			}
		}

		t.Fatal("target slot not found in registry.Slots")

		return ""
	}

	ymA := ymFor(slotA)
	ymB := ymFor(slotB)
	ymC := ymFor(slotC)

	// ymX is "<year>|<month>".
	key := func(ym string, day, hour string) string {
		return backupVersion + fieldSep + ym + fieldSep + day + fieldSep + hour
	}

	want := map[string]string{
		key(ymA, "0", "0"): key(ymA, "0", "0") + fieldsLine(
			"",
			"1",
			"ips=1.1.1.1:3",
			"asn=",
			"countries=RO:2",
			"cities=",
			"urls="+urlEntries(link1+":1", link2+":1", link3+":1"),
			"os=",
			"browsers=",
		),
		key(ymA, "5", "12"): key(ymA, "5", "12") + fieldsLine(
			"",
			"1",
			"ips="+entries("1.1.1.1:7", "8.8.8.8:4"),
			"asn=",
			"countries=US:5",
			"cities=",
			"urls=",
			"os=",
			"browsers=",
		),
		key(ymB, "8", "2"): key(ymB, "8", "2") + fieldsLine(
			"",
			"4",
			"ips=",
			"asn=",
			"countries=",
			"cities=",
			"urls=",
			"os=",
			"browsers=",
		),
		key(ymC, "1", "14"): key(ymC, "1", "14") + fieldsLine(
			"",
			"9",
			"ips=9.9.9.9:6",
			"asn=",
			"countries=DE:3",
			"cities=",
			"urls=",
			"os=",
			"browsers=",
		),
	}

	for wantKey, wantLine := range want {
		gotLine, exists := gotByKey[wantKey]
		if !exists {
			t.Errorf(
				"missing expected line for key %s; all lines:\n%s",
				wantKey,
				buf.String(),
			)

			continue
		}

		assert.Equal(t,
			wantLine,
			gotLine,

			"line mismatch for %s:\n got: %s\nwant: %s",
			wantKey,
			gotLine,
			wantLine,
		)
	}

	registryImported, errCrR := NewRegistryFromExport(backupVersion, bytes.NewReader(buf.Bytes()))
	require.NoError(t,
		errCrR,
		"NewRegistryFromExport failed",
	)

	var reExportBuf bytes.Buffer

	require.NoError(t,
		registryImported.Export(backupVersion, &reExportBuf),
	)

	require.True(t,
		haveSameLines(
			reExportBuf.String(), buf.String(),
		),
	)
}

// haveSameLines checks if two multiline strings contain the exact same lines,
// regardless of order. It treats them as multisets (duplicate lines must match).
func haveSameLines(a, b string) bool {
	// O(1) early exit: If the total byte length differs, they cannot contain
	// the exact same multiset of lines.
	if len(a) != len(b) {
		return false
	}

	// We use a map to count occurrences.
	// Note: This will allocate string keys for the map. See notes below for
	// how to push this to true zero-allocation if needed.
	counts := make(map[string]int)

	// Walk string A and count lines
	for {
		line, rest, found := strings.Cut(a, "\n")
		counts[line]++

		if !found {
			break
		}

		a = rest
	}

	// Walk string B, decrementing counts.
	// If a line isn't in the map or count drops below 0, they don't match.
	for {
		line, rest, found := strings.Cut(b, "\n")
		if counts[line] == 0 {
			return false
		}

		counts[line]--

		if !found {
			break
		}

		b = rest
	}

	// Final verification: ensure all counts returned to exactly 0
	for _, v := range counts {
		if v != 0 {
			return false
		}
	}

	return true
}
