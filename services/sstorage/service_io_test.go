package sstorage

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	geoinfo "github.com/tudorhulban/analytics77/domain/geo-info"
)

func exportToBuffer(t *testing.T, storage *ServiceStorage) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer

	require.NoError(t,
		storage.Export(
			func(geoInfo geoinfo.GeoIPExport) error {
				return geoInfo.WriteBinaryJSONTo(&buf)
			},
		),
	)

	return &buf
}

func readAllFromBuffer(t *testing.T, buf *bytes.Buffer) []geoinfo.GeoIPExport {
	t.Helper()

	reader := bytes.NewReader(buf.Bytes())

	var entries []geoinfo.GeoIPExport

	for {
		geoInfo, couldRead, errRead := geoinfo.ReadGeoIPFrom(reader)
		require.NoError(t, errRead)

		if !couldRead {
			break
		}

		entries = append(entries, geoInfo)
	}

	return entries
}

func TestServiceStorage_Export(t *testing.T) {
	storageSource, errCrSource := NewServiceStorage(t.TempDir())
	require.NoError(t, errCrSource)
	require.NotNil(t, storageSource)

	t.Cleanup(
		func() {
			require.NoError(t, storageSource.Close())
		},
	)

	ip1 := "203.0.113.10"
	ip2 := "203.0.113.20"

	record1 := geoinfo.GeoIP{
		IsPrivate: false,
	}
	record1.ASN.AsNumber = "AS64510"
	record1.ASN.Organization = "Alpha Net"
	record1.ASN.Country = "RO"
	record1.Location.City = "Iași"
	record1.Location.District = "Iași"
	record1.Location.CountryCode = "ROU"
	record1.Location.Postcode = "700000"
	record1.Location.IsEU = true

	record2 := geoinfo.GeoIP{
		IsPrivate: false,
	}
	record2.ASN.AsNumber = "AS64511"
	record2.ASN.Organization = "Beta Net"
	record2.ASN.Country = "DE"
	record2.Location.City = "Berlin"
	record2.Location.District = "Berlin"
	record2.Location.CountryCode = "DEU"
	record2.Location.Postcode = "10115"
	record2.Location.IsEU = true

	// a. Export before records insert
	beforeBuf := exportToBuffer(t, storageSource)
	require.Empty(t,
		readAllFromBuffer(t, beforeBuf),
	)

	// Insert two records
	require.NoError(t,
		storageSource.PutGeoIP(ip1, &record1),
	)
	require.NoError(t,
		storageSource.PutGeoIP(ip2, &record2),
	)

	// b. Export after records insert
	afterInsertBuf := exportToBuffer(t, storageSource)
	require.ElementsMatch(t,
		[]geoinfo.GeoIPExport{
			{IP: ip1, Data: &record1},
			{IP: ip2, Data: &record2},
		},
		readAllFromBuffer(t, afterInsertBuf),
	)

	// Update existing records
	record1Updated := &geoinfo.GeoIP{IsPrivate: false}
	*record1Updated = record1
	record1Updated.Location.City = "Cluj-Napoca"
	record1Updated.Location.Postcode = "400000"

	record2Updated := &geoinfo.GeoIP{IsPrivate: false}
	*record2Updated = record2
	record2Updated.ASN.Organization = "Beta Cloud"
	record2Updated.Location.City = "Munich"
	record2Updated.Location.Postcode = "80331"

	require.NoError(t, storageSource.PutGeoIP(ip1, record1Updated))
	require.NoError(t, storageSource.PutGeoIP(ip2, record2Updated))

	// c. Export after records update
	bufAfterUpdate := exportToBuffer(t, storageSource)
	require.ElementsMatch(t,
		[]geoinfo.GeoIPExport{
			{IP: ip1, Data: record1Updated},
			{IP: ip2, Data: record2Updated},
		},
		readAllFromBuffer(t, bufAfterUpdate),
	)

	storageSource.Export(
		func(geoInfo geoinfo.GeoIPExport) error {
			return geoInfo.WriteTextJONTo(os.Stdout)
		},
	)

	// Load exported buffer into a second storage instance
	storageTarget, errCrTarget := NewServiceStorage(t.TempDir())
	require.NoError(t, errCrTarget)
	require.NotNil(t, storageTarget)

	t.Cleanup(
		func() {
			require.NoError(t, storageTarget.Close())
		},
	)

	require.NoError(t, storageTarget.LoadGeoIP(bufAfterUpdate))

	got1, errGet1 := storageTarget.GetIPGeo(ip1)
	require.NoError(t, errGet1)
	require.Equal(t, record1Updated, got1)

	got2, errGet2 := storageTarget.GetIPGeo(ip2)
	require.NoError(t, errGet2)
	require.Equal(t, record2Updated, got2)
}
