package sstorage

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/domain/analytics"
)

func TestServiceStorage_Inserts(t *testing.T) {
	serviceStorage, errCrServiceStorage := NewServiceStorage(t.TempDir())
	require.NoError(t, errCrServiceStorage)
	require.NotNil(t, serviceStorage)

	t.Cleanup(
		func() {
			require.NoError(t, serviceStorage.Close())
		},
	)

	t.Run(
		"1. put and get geoip",
		func(t *testing.T) {
			ip := "203.0.113.42"

			want := &analytics.GeoIP{
				IsPrivate: false,
			}

			want.ASN.AsNumber = "AS64512"
			want.ASN.Organization = "Example Network"
			want.ASN.Country = "RO"
			want.Location.City = "Iași"
			want.Location.District = "Iași"
			want.Location.CountryCode = "ROU"
			want.Location.Postcode = "700000"
			want.Location.IsEU = true

			require.NoError(t,
				serviceStorage.PutGeoIP(ip, want),
			)

			retrievedGeoIPInfo, errGet := serviceStorage.GetIPGeo(ip)
			require.NoError(t, errGet)
			require.Equal(t,
				want,
				retrievedGeoIPInfo,
			)
		},
	)

	t.Run(
		"2. get missing ip returns ErrIPNotFound",
		func(t *testing.T) {
			retrievedGeoIPInfo, errGet := serviceStorage.GetIPGeo("198.51.100.99")
			require.ErrorIs(t, errGet, ErrIPNotFound)
			require.Nil(t, retrievedGeoIPInfo)
		},
	)

	t.Run(
		"3. overwrite existing ip",
		func(t *testing.T) {
			ip := "203.0.113.77"

			var first analytics.GeoIP

			first.Location.City = "Old City"
			require.NoError(t,
				serviceStorage.PutGeoIP(ip, &first),
			)

			var second analytics.GeoIP

			second.Location.City = "New City"
			require.NoError(t,
				serviceStorage.PutGeoIP(ip, &second),
			)

			retrievedGeoIPInfo, errGet := serviceStorage.GetIPGeo(ip)
			require.NoError(t, errGet)
			require.Equal(t,
				second.Location.City,
				retrievedGeoIPInfo.Location.City,
			)
		},
	)

	t.Run(
		"4. validation errors on put",
		func(t *testing.T) {
			errEmptyIP := serviceStorage.PutGeoIP("", &analytics.GeoIP{})
			require.Error(t, errEmptyIP)

			errNilVal := serviceStorage.PutGeoIP("203.0.113.1", nil)
			require.Error(t, errNilVal)
		},
	)
}
