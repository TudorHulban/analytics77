package datacenter

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/fixtures"
)

func TestDatacenter_Export_Import(t *testing.T) {
	datacenter, errCr := NewDataCenter(
		ParamsNewDataCenter{
			DefaultIANALocation:  fixtures.DefaultLocationIANA,
			DefaultSiteToPresent: t.Name(),
		},
	)
	require.NoError(t, errCr)
	require.NotNil(t, datacenter)

	datacenter.ExportConfiguration(os.Stdout)
}
