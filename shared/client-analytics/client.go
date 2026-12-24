package clientanalytics

import (
	"encoding/gob"
	"net"
	"net/http"
	"time"

	"github.com/tudorhulban/analytics77/infra"
	"github.com/tudorhulban/analytics77/shared"
	"github.com/tudorhulban/hxerrors"
)

type ClientAnalytics struct {
	connectionClient net.Conn // TODO: move to gob.NewEncoder

	siteName        string
	transportSocket string // held in state for future reconnection handling.

}

// Stopping the client is necessary for resources deallocation.
func NewClientAnalytics(forSiteName string, transport infra.ITransport) (*ClientAnalytics, error) {
	if transport == nil {
		return nil, hxerrors.ErrNilInput{
			InputName: "transport",
		}
	}

	connClient, errListener := net.Dial( //nolint:noctx
		"tcp",
		transport.ListeningAddress(),
	)
	if errListener != nil {
		return nil,
			hxerrors.ErrInfrastructure{
				Issue:              errListener,
				NameInfrastructure: "ClientAnalytics",
				Caller:             "NewClientAnalytics",
			}
	}

	return &ClientAnalytics{
			siteName:         forSiteName,
			transportSocket:  transport.ListeningAddress(),
			connectionClient: connClient,
		},
		nil
}

type ParamsRequest struct {
	Header http.Header

	IPRaw string
	Slug  string
}

func (client *ClientAnalytics) RequestFrom(params *ParamsRequest) error {
	ip := net.ParseIP(params.IPRaw)
	if ip == nil {
		return hxerrors.ErrNilInput{
			InputName: "ipRaw",
		}
	}

	return gob.
		NewEncoder(client.connectionClient).
		Encode(
			[]shared.Request{
				{
					Header: params.Header,

					ToRemoteAddr: client.siteName,
					FromHost:     ip.String(),
					Slug:         params.Slug,

					AtTimestampUTC: time.Now().UTC().Unix(),
				},
			},
		)
}

func (client *ClientAnalytics) Stop() error {
	return client.connectionClient.Close()
}
