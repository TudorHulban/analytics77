package clientanalytics

import (
	"github.com/tudorhulban/analytics77/infra"
	"github.com/tudorhulban/hxerrors"
)

type ClientAnalytics struct {
	transportListeningAddress string
}

func NewClientAnalytics(transport infra.ITransport) (*ClientAnalytics, error) {
	if transport == nil {
		return nil, hxerrors.ErrNilInput{
			InputName: "transport",
		}
	}

	return &ClientAnalytics{
			transportListeningAddress: transport.ListeningAddress(),
		},
		nil
}
