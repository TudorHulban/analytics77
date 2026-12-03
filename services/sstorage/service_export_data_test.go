package sstorage

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/domain/analytics"
)

func exportToBuffer(t *testing.T, storage *ServiceStorage) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer

	errExport := storage.Export(
		func(entry GeoIPExport) error {
			return entry.writeTo(&buf)
		},
	)
	require.NoError(t, errExport)

	return &buf
}

func readAllFromBuffer(t *testing.T, buf *bytes.Buffer) []GeoIPExport {
	t.Helper()

	reader := bytes.NewReader(buf.Bytes())

	var entries []GeoIPExport

	for {
		entry, ok, errRead := readGeoIPFrom(reader)
		require.NoError(t, errRead)

		if !ok {
			break
		}

		entries = append(entries, entry)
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

	rec1 := analytics.GeoIP{
		IsPrivate: false,
	}
	rec1.ASN.AsNumber = "AS64510"
	rec1.ASN.Organization = "Alpha Net"
	rec1.ASN.Country = "RO"
	rec1.Location.City = "Iași"
	rec1.Location.District = "Iași"
	rec1.Location.CountryCode = "ROU"
	rec1.Location.Postcode = "700000"
	rec1.Location.IsEU = true

	rec2 := analytics.GeoIP{
		IsPrivate: false,
	}
	rec2.ASN.AsNumber = "AS64511"
	rec2.ASN.Organization = "Beta Net"
	rec2.ASN.Country = "DE"
	rec2.Location.City = "Berlin"
	rec2.Location.District = "Berlin"
	rec2.Location.CountryCode = "DEU"
	rec2.Location.Postcode = "10115"
	rec2.Location.IsEU = true

	// a. Export before records insert
	beforeBuf := exportToBuffer(t, storageSource)
	require.Empty(t, readAllFromBuffer(t, beforeBuf))

	// Insert two records
	require.NoError(t,
		storageSource.PutGeoIP(ip1, &rec1),
	)
	require.NoError(t,
		storageSource.PutGeoIP(ip2, &rec2),
	)

	// b. Export after records insert
	afterInsertBuf := exportToBuffer(t, storageSource)
	require.ElementsMatch(t,
		[]GeoIPExport{
			{IP: ip1, Data: &rec1},
			{IP: ip2, Data: &rec2},
		},
		readAllFromBuffer(t, afterInsertBuf),
	)

	// Update existing records
	rec1Updated := &analytics.GeoIP{IsPrivate: false}
	*rec1Updated = rec1
	rec1Updated.Location.City = "Cluj-Napoca"
	rec1Updated.Location.Postcode = "400000"

	rec2Updated := &analytics.GeoIP{IsPrivate: false}
	*rec2Updated = rec2
	rec2Updated.ASN.Organization = "Beta Cloud"
	rec2Updated.Location.City = "Munich"
	rec2Updated.Location.Postcode = "80331"

	require.NoError(t, storageSource.PutGeoIP(ip1, rec1Updated))
	require.NoError(t, storageSource.PutGeoIP(ip2, rec2Updated))

	// c. Export after records update
	afterUpdateBuf := exportToBuffer(t, storageSource)
	require.ElementsMatch(t,
		[]GeoIPExport{
			{IP: ip1, Data: rec1Updated},
			{IP: ip2, Data: rec2Updated},
		},
		readAllFromBuffer(t, afterUpdateBuf),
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

	require.NoError(t, storageTarget.LoadGeoIP(afterUpdateBuf))

	got1, errGet1 := storageTarget.GetIPGeo(ip1)
	require.NoError(t, errGet1)
	require.Equal(t, rec1Updated, got1)

	got2, errGet2 := storageTarget.GetIPGeo(ip2)
	require.NoError(t, errGet2)
	require.Equal(t, rec2Updated, got2)
}
