package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	appanalytics "github.com/tudorhulban/analytics77/app-analytics"
	"github.com/tudorhulban/analytics77/cmd"
	"github.com/tudorhulban/analytics77/helpers"
	"github.com/tudorhulban/analytics77/infra/initialization"
	"github.com/tudorhulban/hxerrors"
)

// Use
// go run . export.1798551071
// if app should be created from previous export.

func main() {
	configRaw := initialization.GetConfigurationRaw(cmd.PathConfig)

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

	var pathBackup string

	if len(os.Args) > 1 {
		pathBackup = os.Args[1]
	}

	app := appanalytics.InitializeApp(
		&appanalytics.ParamsInitializeApp{
			ConfigPortRPC:  configuration.PortRPC,
			ConfigPortHTTP: configuration.PortHTTP,

			PathFilesPublic: cmd.PublicFolder,
			PathLogFile:     configuration.PathLogFile,
			PathStorage:     configuration.PathStorage,
			PathBackup:      pathBackup,

			KeyGeolocationAPI: os.Getenv(cmd.OSAPIGeolocation),

			Sites: configuration.Sites,
		},

		&appanalytics.PiersInitializeApp{
			Writer:   os.Stderr,
			FuncExit: os.Exit,
		},
	)

	defer func() {
		version := strconv.FormatInt(time.Now().UTC().Unix(), 10)
		w := &helpers.SuffixWriter{
			Suffix: version,
		}

		if err := app.Datacenter.ExportFull(version, w); err != nil {
			log.Println("export failed:", err)
		}

		if w.FileHandler != nil {
			fmt.Println("wrote:", w.FileHandler.Name())
			_ = w.FileHandler.Close()
		}
	}()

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
