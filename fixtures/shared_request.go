package fixtures

import (
	"time"

	"github.com/tudorhulban/analytics77/shared"
)

// withHost can be host or site name.
func NewRequest(withHost, withIP string) shared.Request {
	return shared.Request{
		// Fallback address (with dummy port so net.SplitHostPort does not fail)
		ToRemoteAddr: withIP + ":12345",
		FromHost:     withHost,

		Header: map[string][]string{
			"X-Forwarded-For": {withIP},
			"X-Real-IP":       {withIP},
		},

		AtTimestampUTC: time.Now().UTC().Unix(),
	}
}

// withHost can be host or site name.
func NewRequests(withHost string, withIPs ...string) shared.Requests {
	result := make([]shared.Request, len(withIPs))

	for ix, withIP := range withIPs {
		result[ix] = NewRequest(withHost, withIP)
	}

	return result
}
