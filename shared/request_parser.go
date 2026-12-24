package shared

import (
	"errors"
	"fmt"
	"net"
	"net/netip"

	geoinfo "github.com/tudorhulban/analytics77/domain/geo-info"
	"github.com/tudorhulban/analytics77/services/sgeo"
	"github.com/tudorhulban/hxhelpers"
)

type Request struct {
	Header map[string][]string // used in understanding the user agent.

	ToRemoteAddr string
	FromHost     string
	Slug         string

	AtTimestampUTC int64
}

func (req Request) AsParamsAddEvent(geo *sgeo.ServiceGeo) (*ParamsAddEvent, error) {
	if geo == nil {
		return nil,
			errors.New(
				"AsParamsAddEvent - passed ServiceGeo is nil",
			)
	}

	host, _, errHost := net.SplitHostPort(req.FromHost)
	if errHost != nil {
		host = req.FromHost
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

	return &ParamsAddEvent{
			SiteKey: hxhelpers.Ternary(
				len(req.ToRemoteAddr) == 0,

				host,
				req.ToRemoteAddr,
			),
			Country: geoInfo.Location.CountryCode,
			City:    geoInfo.Location.City,

			IP: ip.String(),

			Slug: req.Slug,
			Browser: getBrowser(
				req.Header["Sec-Ch-Ua"],
				req.Header["User-Agent"],
			),
			OperatingSystem: getOS(
				req.Header,
			),

			ASNOrganization: geoInfo.ASN.Organization,
			TimestampUTC:    req.AtTimestampUTC,
			IsPrivateIP:     geoInfo.IsPrivate,
		},
		nil
}

type Requests []Request
