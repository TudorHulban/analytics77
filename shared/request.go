package shared

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"

	"github.com/tudorhulban/analytics77/domain"
	geoinfo "github.com/tudorhulban/analytics77/domain/geo-info"
	"github.com/tudorhulban/analytics77/services/sgeo"
	"github.com/tudorhulban/hxhelpers"
)

type Request struct {
	Header map[string][]string // used in understanding the user agent.
	// URL    *url.URL

	ToRemoteAddr string
	ToHost       string

	TimestampUTC int64
}

func (req Request) AsParamsAddEvent(geo *sgeo.ServiceGeo) (*ParamsAddEvent, error) {
	if geo == nil {
		return nil,
			errors.New(
				"AsParamsAddEvent - passed ServiceGeo is nil",
			)
	}

	host, _, errHost := net.SplitHostPort(req.ToRemoteAddr)
	if errHost != nil {
		host = req.ToRemoteAddr
	}

	ip, errParseIP := netip.ParseAddr(host)
	if errParseIP != nil {
		return nil,
			fmt.Errorf(
				"parsing IP: %s: %w",

				ip,
				errParseIP,
			)
	}

	geoInfo := geoinfo.GeoIP{
		IsPrivate: true,
	}

	if !ip.IsPrivate() && !ip.IsLoopback() {
		responseGeo, errGeo := geo.GetIPGeo(ip)
		if errGeo != nil {
			return nil,
				fmt.Errorf(
					"geo call for IP: %s: %w",

					ip,
					errGeo,
				)
		}

		geoInfo = *responseGeo
	}

	userAgent := req.Header["User-Agent"]

	var uaString string

	if len(userAgent) > 0 {
		uaString = userAgent[0]
	}

	var browser domain.Browser

	switch {
	case strings.Contains(uaString, "CriOS"):
		browser = domain.Chrome

	case strings.Contains(uaString, "Safari") && !strings.Contains(uaString, "Chrome"):
		browser = domain.Safari

	case strings.Contains(uaString, "Edg"):
		browser = domain.Edge

	case strings.Contains(uaString, "Firefox"):
		browser = domain.Firefox

	case strings.Contains(uaString, "Brave"):
		browser = domain.Brave

	case strings.Contains(uaString, "Chrome"):
		browser = domain.Chrome

	default:
		browser = 0
	}

	return &ParamsAddEvent{
			SiteKey: hxhelpers.Ternary(
				len(req.ToHost) == 0,

				host,
				req.ToHost,
			),
			Country: geoInfo.Location.CountryCode,
			City:    geoInfo.Location.City,

			IP:      ip.String(),
			Browser: browser,

			ASNOrganization: geoInfo.ASN.Organization,
			TimestampUTC:    req.TimestampUTC,
			IsPrivateIP:     geoInfo.IsPrivate,
		},
		nil
}

type Requests []Request
