package main

import (
	"errors"
	"fmt"

	"github.com/tudorhulban/analytics77/cmd"
)

type configurationDebugger struct {
	ServerSocket string
	SiteName     string
}

func extractDebuggerConfig(raw map[string]any) (*configurationDebugger, error) {
	debug, exists := raw[_NameSectionDebug].(map[string]any)
	if !exists {
		return nil,
			errors.New(
				"invalid or missing debug configuration",
			)
	}

	// Go defaults JSON numbers to float64.
	// Type assertions return the zero-value (empty string / 0) if they fail.
	host, couldCastHost := debug[_HostServer].(string)
	if !couldCastHost {
		return nil,
			fmt.Errorf(
				"invalid host as %v",
				debug[_HostServer],
			)
	}

	port, couldCastPort := debug[cmd.PortRPC].(float64)
	if !couldCastPort {
		return nil,
			fmt.Errorf(
				"invalid port as %v",
				debug["port"],
			)
	}

	initialization, exists := debug[_NameSectionInit].(map[string]any)
	if !exists {
		return nil,
			fmt.Errorf(
				"invalid or missing %s configuration",
				_NameSectionInit,
			)
	}

	siteName, couldCastSiteName := initialization[_NameSite].(string)
	if !couldCastSiteName {
		return nil,
			fmt.Errorf(
				"invalid site / local name extracted from %v",
				initialization,
			)
	}

	return &configurationDebugger{
			ServerSocket: fmt.Sprintf(
				"%s:%d",

				host,
				int(port),
			),
			SiteName: siteName,
		},
		nil
}
