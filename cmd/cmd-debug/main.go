package main

import (
	"fmt"
	"net"
	"os"

	"github.com/tudorhulban/analytics77/cmd"
	"github.com/tudorhulban/analytics77/fixtures"
	"github.com/tudorhulban/analytics77/infra/initialization"
	clientanalytics "github.com/tudorhulban/analytics77/shared/client-analytics"
	"github.com/tudorhulban/hxerrors"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println(
			"Error: Please provide an IP address as the first argument.",
		)
		fmt.Println(
			"Usage: go run main.go <IP_ADDRESS>",
		)

		os.Exit(
			hxerrors.OSExitForApplicationIssues,
		)
	}

	ipRaw := os.Args[1]

	ip := net.ParseIP(ipRaw)
	if ip == nil {
		fmt.Printf(
			"Error: '%s' is not a valid IP address.\n",
			ipRaw,
		)

		os.Exit(
			hxerrors.OSExitForApplicationIssues,
		)
	}

	configRaw := initialization.GetConfigurationRaw(cmd.PathConfig)

	config, errParse := extractDebuggerConfig(configRaw)
	if errParse != nil {
		fmt.Printf(
			"error extract configuration: %s\n",
			errParse.Error(),
		)

		os.Exit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	connClient, errListener := net.Dial( //nolint:noctx
		"tcp",
		config.ServerSocket,
	)
	if errListener != nil {
		fmt.Printf(
			"error connecting server: %s\n",
			errListener.Error(),
		)

		os.Exit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	clientAnalytics, errCrClient := clientanalytics.NewClientAnalytics(
		config.SiteName,
		fixtures.NewFixtureTransport(config.ServerSocket),
	)
	if errCrClient != nil {
		fmt.Printf(
			"error connecting server: %s\n",
			errCrClient.Error(),
		)

		os.Exit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	if errTransmit := clientAnalytics.RequestFrom(
		&clientanalytics.ParamsRequest{
			IPRaw: ipRaw,
		},
	); errTransmit != nil {
		fmt.Printf(
			"error encoding request: %s\n",
			errTransmit.Error(),
		)

		os.Exit(
			hxerrors.OSExitForInfrastructureIssues,
		)
	}

	_ = connClient.Close()
}
