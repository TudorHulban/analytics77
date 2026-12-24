package shared

import (
	"encoding/gob"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tudorhulban/analytics77/cmd"
	"github.com/tudorhulban/analytics77/domain"
	"github.com/tudorhulban/analytics77/services/sgeo"
	"github.com/tudorhulban/analytics77/services/sstorage"
	"github.com/tudorhulban/hxhelpers"
)

func ForwardAnalytics(r *http.Request, encoder *gob.Encoder) error {
	flat := Request{
		ToRemoteAddr: r.RemoteAddr,
		FromHost:     r.Host,

		Header: r.Header,
	}

	// This streams the raw binary directly across the TCP socket
	return encoder.Encode(flat)
}

func TestRequest_AsParamsAddEvent(t *testing.T) {
	siteName := "some-site.eu"

	serviceStorage, errCrServiceStorage := sstorage.NewServiceStorage(t.TempDir())
	require.NoError(t, errCrServiceStorage)
	require.NotNil(t, serviceStorage)

	t.Cleanup(
		func() {
			require.NoError(t, serviceStorage.Close())
		},
	)

	apiKey := os.Getenv(cmd.OSAPIGeolocation)

	serviceGeo, errCrServiceGeo := sgeo.NewServiceGeo(
		&sgeo.ParamsNewServiceGeo{
			APIKeyGeolocation: apiKey,
		},
		serviceStorage,
	)
	require.NoError(t, errCrServiceGeo)
	require.NotNil(t, serviceGeo)

	tests := []struct {
		validate func(t *testing.T, res *ParamsAddEvent)

		name        string
		errContains string
		request     Request

		skipServiceGeo bool
		wantError      bool
	}{
		{
			name: "1. No Error - Request timestamp is zero.",
			request: Request{
				ToRemoteAddr: "127.0.0.1:8080",
				FromHost:     "127.0.0.1",
			},

			wantError: false,
		},
		{
			name:        "2. Error - ServiceGeo is nil",
			errContains: "AsParamsAddEvent - passed ServiceGeo is nil",
			request: Request{
				ToRemoteAddr: "127.0.0.1:8080",
				FromHost:     "127.0.0.1",
			},

			skipServiceGeo: true,
			wantError:      true,
		},
		{
			name: "3. Error - Invalid IP Address",
			request: Request{
				ToRemoteAddr: siteName,
				FromHost:     "not-an-ip-address",
			},

			wantError: true, // Should fail at netip.ParseAddr
		},
		{
			name: "4. Happy Path - Chrome User Agent and Valid Parse",
			request: Request{
				ToRemoteAddr: siteName,
				FromHost:     "82.77.237.37:53",

				Header: map[string][]string{
					"User-Agent": {"Mozilla/5.0 Chrome/120.0.0.0"},
				},
				AtTimestampUTC: 1717500000,
			},

			wantError: false,

			validate: func(t *testing.T, res *ParamsAddEvent) {
				t.Helper()

				assert.Equal(t,
					siteName,
					res.SiteKey,
				)
				assert.NotZero(t, res.Country)
				assert.NotZero(t, res.City)

				assert.Equal(t,
					"82.77.237.37",
					res.IP,
				)
				assert.Equal(t, domain.Chrome, res.Browser)
				assert.NotZero(t, res.ASNOrganization)

				require.EqualValues(t,
					1717500000,
					res.TimestampUTC,
					"timestamp mismtch",
				)
			},
		},
		{
			name: "5. Happy Path - Safari User Agent Fallback (No Chrome)",
			request: Request{
				ToRemoteAddr: siteName,
				FromHost:     "127.0.0.1",

				Header: map[string][]string{
					"User-Agent": {"Mozilla/5.0 Safari/605.1.15"},
				},
			},

			wantError: false,

			validate: func(t *testing.T, res *ParamsAddEvent) {
				t.Helper()

				assert.Equal(t,
					siteName,
					res.SiteKey,
					"should failback to IP",
				)
				assert.Equal(t, domain.Safari, res.Browser)
			},
		},
		{
			name: "6. Happy Path - Unknown Browser Default",
			request: Request{
				ToRemoteAddr: siteName,
				FromHost:     "127.0.0.1",

				Header: map[string][]string{
					"User-Agent": {"Curl/7.81.0"},
				},
			},

			wantError: false,

			validate: func(t *testing.T, res *ParamsAddEvent) {
				t.Helper()

				assert.Equal(t, domain.Browser(0), res.Browser)
			},
		},
	}

	for _, tc := range tests {
		t.Run(
			tc.name,
			func(t *testing.T) {
				result, errTransformation := tc.request.
					AsParamsAddEvent(
						hxhelpers.Ternary(
							tc.skipServiceGeo,

							nil,
							serviceGeo,
						),
					)

				if tc.wantError {
					require.Error(t, errTransformation)

					if tc.errContains != "" {
						assert.Contains(t, errTransformation.Error(), tc.errContains)
					}

					assert.Nil(t, result)

					return
				}

				require.NoError(t, errTransformation)
				require.NotNil(t, result)

				if tc.validate != nil {
					tc.validate(t, result)
				}
			},
		)
	}
}
