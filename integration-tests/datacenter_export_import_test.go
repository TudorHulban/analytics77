package integrationtests

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/domain"
	"github.com/tudorhulban/analytics77/domain/site"
	"github.com/tudorhulban/analytics77/fixtures"
	"github.com/tudorhulban/analytics77/infra/datacenter"
	"github.com/tudorhulban/analytics77/shared"
)

func TestDatacenter_Export_Import(t *testing.T) {
	siteName1, siteName2 := "S1", "S2"

	dc, errCr := datacenter.NewDataCenter(
		datacenter.ParamsNewDataCenter{
			DefaultIANALocation:  fixtures.DefaultLocationIANA,
			DefaultSiteToPresent: t.Name(),

			Sites: []*site.Site{
				{
					Name:         site.SiteName(siteName1),
					SiteLocation: "Europe/Bucharest",
				},
				{
					Name:         site.SiteName(siteName2),
					SiteLocation: "Europe/Budapest",
				},
			},
		},
	)
	require.NoError(t, errCr)
	require.NotNil(t, dc)
	require.Len(t,
		dc.GetSiteNames(),
		2,
	)

	request1 := shared.ParamsAddEvent{
		SiteKey: siteName1,
		IP:      "127.0.0.1",

		Browser:         domain.Brave,
		OperatingSystem: domain.Linux,
		IsPrivateIP:     true,

		TimestampUTC: time.Now().UTC().Unix(),
	}
	require.Empty(t,
		dc.AddEvents(&request1),
	)

	request2 := shared.ParamsAddEvent{
		SiteKey: siteName2,
		IP:      "127.0.0.1",

		Browser:         domain.Safari,
		OperatingSystem: domain.IOS,
		IsPrivateIP:     true,

		TimestampUTC: time.Now().UTC().Unix(),
	}
	require.Empty(t,
		dc.AddEvents(&request2),
	)

	var buf bytes.Buffer

	dc.ExportFull(
		t.Name(),
		&buf,
	)

	fmt.Println(buf.String())

	var dcFromImport datacenter.DataCenter

	datacenter.WithTimeNowUTC()(&dcFromImport)

	require.NoError(t,
		dcFromImport.Import(&buf),
	)

	dcFromImport.ExportFull(
		t.Name(),
		os.Stdout,
	)
}
