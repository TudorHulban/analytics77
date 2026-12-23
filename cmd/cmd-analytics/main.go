package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	appanalytics "github.com/tudorhulban/analytics77/app-analytics"
	"github.com/tudorhulban/analytics77/cmd"
	"github.com/tudorhulban/analytics77/infra/initialization"
	"github.com/tudorhulban/hxerrors"
)

func main() {
	configRaw := initialization.GetConfigurationRaw(cmd.PathConfig)

	// dir, _ := os.Getwd()
	// fmt.Println("Current Working Directory:", dir)

	configuration, errParse := initialization.NewConfiguration(configRaw)
	if errParse != nil {
		fmt.Printf(
			"error extract configuration: %s\n",
			errParse.Error(),
		)

		os.Exit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	// fmt.Println(configuration)
	// fmt.Println(
	// 	len(configuration.Sites),
	// 	configuration.Sites[0].Name,
	// )

	// Context that cancels on SIGINT or SIGTERM
	ctx, stop := signal.NotifyContext(
		context.Background(),

		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// If a SECOND signal arrives while we're still shutting down,
	// bail out immediately instead of hanging forever.
	go func() {
		<-ctx.Done() // first Ctrl+C: begin graceful shutdown
		stop()       // restore default signal behavior

		chSignal := make(chan os.Signal, 1)

		signal.Notify(chSignal, os.Interrupt, syscall.SIGTERM)
		<-chSignal // second Ctrl+C: force it

		fmt.Println("\nforced shutdown, exiting immediately")

		os.Exit(1)
	}()

	app := appanalytics.InitializeApp(
		&appanalytics.ParamsInitializeApp{
			ConfigPortRPC:  configuration.PortRPC,
			ConfigPortHTTP: configuration.PortHTTP,

			PathFilesPublic: cmd.PublicFolder,
			PathLogFile:     configuration.PathLogFile,
			PathStorage:     configuration.PathStorage,

			KeyGeolocationAPI: os.Getenv(cmd.OSAPIGeolocation),

			Sites: configuration.Sites,
		},

		&appanalytics.PiersInitializeApp{
			Writer:   os.Stderr,
			FuncExit: os.Exit,
		},
	)

	// context.Canceled is not an error — it is the shutdown request itself
	if errStart := app.Start(ctx); errStart != nil {
		fmt.Printf(
			"error application start: %s\n",
			errStart.Error(),
		)

		os.Exit(
			hxerrors.OSExitForApplicationIssues,
		)
	}
}
