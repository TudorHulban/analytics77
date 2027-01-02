package fixtures

import (
	"fmt"
	"io"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/domain"
)

type ParamsNewDataset struct {
	Version string

	MaxNumberBrowsers         uint16
	MaxNumberOperatingSystems uint16
}

type clientProfile struct {
	ip      string
	asn     string
	country string
	city    string
}

func NewDataset(t *testing.T, params *ParamsNewDataset, w io.Writer) {
	t.Helper()

	loc, errLoadLocation := time.LoadLocation("Europe/Bucharest")
	require.NoError(t, errLoadLocation)

	rng := rand.New(rand.NewSource(1)) //nolint:gosec
	sites := []string{
		"siteA",
		// "siteB",
	}

	const (
		usa     = "USA"
		sanJose = "San Jose"
	)

	// Exact PoP may vary under anycast.
	profiles := []clientProfile{
		{
			ip:      "1.1.1.1",
			asn:     "AS13335",
			country: "AUS",
			city:    "South Brisbane",
		},
		{
			ip:      "8.8.8.8",
			asn:     "AS15169",
			country: usa,
			city:    "Mountain View",
		},
		{
			ip:      "9.9.9.9",
			asn:     "AS19281",
			country: "DEU",
			city:    "Berlin",
		},
		{
			ip:      "185.220.101.4",
			asn:     "AS205100",
			country: "ROU",
			city:    "Bucharest",
		},
		{
			ip:      "1.0.0.1", // Cloudflare secondary
			asn:     "AS13335",
			country: "AUS",
			city:    "South Brisbane",
		},
		{
			ip:      "8.8.4.4", // Google Public DNS secondary
			asn:     "AS15169",
			country: usa,
			city:    "Mountain View",
		},
		{
			ip:      "149.112.112.112", // Quad9 secondary
			asn:     "AS19281",
			country: usa,
			city:    "Berkeley",
		},
		{
			ip:      "208.67.222.222", // Cisco OpenDNS / Umbrella primary
			asn:     "AS36692",
			country: usa,
			city:    sanJose,
		},
		{
			ip:      "208.67.220.220", // Cisco OpenDNS / Umbrella secondary
			asn:     "AS36692",
			country: usa,
			city:    sanJose,
		},
		{
			ip:      "94.140.14.14", // AdGuard DNS primary
			asn:     "AS212772",
			country: "CYP",
			city:    "Limassol",
		},
		{
			ip:      "45.90.28.0", // NextDNS anycast prefix anchor
			asn:     "AS34939",
			country: usa,
			city:    "Wilmington",
		},
		{
			ip:      "76.76.2.0", // Control D anycast DNS
			asn:     "AS398962",
			country: "CAN",
			city:    "Toronto",
		},
		{
			ip:      "185.228.168.168", // CleanBrowsing Family Filter
			asn:     "AS205157",
			country: usa,
			city:    sanJose,
		},
		{
			ip:      "77.88.8.8", // Yandex DNS
			asn:     "AS13238",
			country: "RUS",
			city:    "Moscow",
		},
	}
	urls := []string{
		"/",
		"/docs",
		"/pricing",
	}

	maxBrowsers := min(int(params.MaxNumberBrowsers), int(domain.SamsungInternet))
	maxOS := min(int(params.MaxNumberOperatingSystems), int(domain.IOS))

	_, errWriteHeader := w.Write(
		[]byte("{\"default_iana_location\":\"Europe/Bucharest\",\"default_site_to_present\":\"siteA\",\"site_names\":[\"siteA\",\"siteB\"]}\n"),
	)
	require.NoError(t, errWriteHeader)

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	end := time.Date(2026, 12, 30, 0, 0, 0, 0, loc)

	for _, site := range sites {
		for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
			hour := 9 + rng.Intn(12)

			profile := profiles[rng.Intn(len(profiles))]
			url := urls[rng.Intn(len(urls))]

			osEnum := domain.OS(0)
			if maxOS > 0 {
				osEnum = domain.OS(rng.Intn(maxOS) + 1) //nolint:gosec
			}

			browserEnum := domain.Browser(0)
			if maxBrowsers > 0 {
				browserEnum = domain.Browser(rng.Intn(maxBrowsers) + 1) //nolint:gosec
			}

			osCount := 1 + rng.Intn(3)
			browserCount := 1 + rng.Intn(3)

			_, errWriteLine := fmt.Fprintf(
				w,
				"%s|Europe/Bucharest|%s|%04d|%02d|%02d|%02d|1|ips=%s:1|asn=%s:1|countries=%s:1|cities=%s:1|urls=%s:1|os=%d:%d|browsers=%d:%d\n",

				site,
				params.Version,
				day.Year(),
				int(day.Month()),
				day.Day(),
				hour,
				profile.ip,
				profile.asn,
				profile.country,
				profile.city,
				url,
				osEnum,
				osCount,
				browserEnum,
				browserCount,
			)

			require.NoError(t, errWriteLine)
		}
	}
}
