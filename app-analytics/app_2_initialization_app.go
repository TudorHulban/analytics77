package appanalytics

import (
	"fmt"
	"io"
	"net"
	"os"

	"github.com/TudorHulban/hxgo/helpers/ws"
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/favicon"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/tudorhulban/analytics77/cmd"
	"github.com/tudorhulban/analytics77/domain/site"
	"github.com/tudorhulban/analytics77/fixtures"
	"github.com/tudorhulban/analytics77/helpers"
	"github.com/tudorhulban/analytics77/infra/datacenter"
	transporttcp "github.com/tudorhulban/analytics77/infra/transport-tcp"
	"github.com/tudorhulban/analytics77/services/sanalytics"
	"github.com/tudorhulban/analytics77/services/sgeo"
	"github.com/tudorhulban/analytics77/services/slogging"
	"github.com/tudorhulban/analytics77/services/sstorage"
	clientanalytics "github.com/tudorhulban/analytics77/shared/client-analytics"
	"github.com/tudorhulban/hxerrors"
	"github.com/tudorhulban/hxhelpers"
)

type ParamsInitializeApp struct {
	ConfigPortRPC   string
	ConfigPortHTTP  string
	PathFilesPublic string

	PathStorage string

	KeyGeolocationAPI string
	PathLogFile       string

	PathBackup string // if not zero create datacenter from backup.

	Sites []*site.Site
}

type PiersInitializeApp struct {
	Writer   io.Writer
	FuncExit func(int)
}

func InitializeApp(params *ParamsInitializeApp, piers *PiersInitializeApp) *App {
	// validating piers
	if piers.Writer == nil {
		piers.Writer = os.Stderr
	}

	if piers.FuncExit == nil {
		piers.FuncExit = os.Exit
	}

	// validating params
	if len(params.PathStorage) == 0 {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp (passed params): %s\n",
			hxerrors.ErrNilInput{
				InputName: "PathStorage",
			}.
				Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	if len(params.KeyGeolocationAPI) == 0 {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp (passed params): %s\n",
			hxerrors.ErrNilInput{
				InputName: "KeyGeolocationAPI",
			}.
				Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	serviceStorage, errCrServiceStorage := sstorage.NewServiceStorage(
		params.PathStorage,
	)
	if errCrServiceStorage != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create service storage: %s\n",
			errCrServiceStorage.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	serviceGeo, errCrServiceGeo := sgeo.NewServiceGeo(
		&sgeo.ParamsNewServiceGeo{
			APIKeyGeolocation: os.Getenv(cmd.OSAPIGeolocation),
		},
		serviceStorage,
	)
	if errCrServiceGeo != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create service storage: %s\n",
			errCrServiceGeo.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForConfigurationIssues,
		)
	}

	listener, errListener := net.Listen( //nolint:noctx
		"tcp",
		fmt.Sprintf(
			"127.0.0.1:%s",
			params.ConfigPortRPC,
		),
	)
	if errListener != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create listener: %s\n",
			errListener.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForConnectivityIssues,
		)
	}

	serviceLogging, fnCloseLogging, errCrServiceLogging := slogging.NewServiceLogging(params.PathLogFile, os.Stdout)
	if errCrServiceLogging != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create servce logging: %s\n",
			errCrServiceLogging.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForLoggingIssues,
		)
	}

	var dataCenter *datacenter.DataCenter

	if len(params.PathBackup) == 0 {
		var errCrDatacenter error

		dataCenter, errCrDatacenter = datacenter.NewDataCenter(
			datacenter.ParamsNewDataCenter{
				DefaultIANALocation: fixtures.DefaultLocationIANA,
				DefaultSiteToPresent: hxhelpers.
					TernaryLazy(
						len(params.Sites) > 0,

						func() string {
							return string(params.Sites[0].Name)
						},
						func() string {
							return ""
						},
					),

				Sites: params.Sites,
			},
		)
		if errCrDatacenter != nil {
			fmt.Fprintf(
				piers.Writer,
				"error InitializeApp - create datacenter: %s\n",
				errCrDatacenter.Error(),
			)

			piers.FuncExit(
				hxerrors.OSExitForPersistenceIssues,
			)
		}
	} else {
		var loaded datacenter.DataCenter

		datacenter.WithTimeNowUTC()(&loaded)

		reader, errCr := helpers.ReaderFromPath(params.PathBackup)
		if errCr != nil {
			fmt.Fprintf(
				piers.Writer,
				"error InitializeApp - backup read: %s\n",
				errCr.Error(),
			)

			piers.FuncExit(
				hxerrors.OSExitForFileOperationsIssues,
			)
		}

		if errImport := dataCenter.Import(reader); errImport != nil {
			fmt.Fprintf(
				piers.Writer,
				"error InitializeApp - import backup: %s\n",
				errImport.Error(),
			)

			piers.FuncExit(
				hxerrors.OSExitForFileOperationsIssues,
			)
		}

		dataCenter = &loaded
	}

	serviceAnalytics, errCrServiceAnalytics := sanalytics.NewServiceAnalytics(
		&sanalytics.PiersNewServiceAnalytics{
			Datacenter: dataCenter,
		},
	)
	if errCrServiceAnalytics != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create service analytics: %s\n",
			errCrServiceAnalytics.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForPersistenceIssues,
		)
	}

	transportTCP, errCrTransport := transporttcp.NewTransportTCP(
		listener,
		&transporttcp.PiersNewTransportTCP{
			ServiceLogging: serviceLogging,
			ServiceGeo:     serviceGeo,
			Datacenter:     dataCenter,
		},
	)
	if errCrTransport != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create transport TCP: %s\n",
			errCrTransport.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForConnectivityIssues,
		)
	}

	transportWS := ws.NewServer()

	transportHTTP := fiber.New(
		fiber.Config{
			BodyLimit: 1 * 1024 * 1024, // in mb
		},
	)

	transportHTTP.Use(
		favicon.New(
			favicon.Config{
				File: "./public/favicon.ico",
			},
		),
	)

	transportHTTP.Use(
		_RoutesWS,

		func(c fiber.Ctx) error {
			if c.Get("Upgrade") == "websocket" {
				return c.Next()
			}

			return fiber.ErrUpgradeRequired
		},
	)
	transportHTTP.Get(
		"/ws",
		websocket.New(transportWS.HandleWebSocket),
	)

	transportHTTP.Get(
		"/public/*",
		static.New(params.PathFilesPublic),
	)

	// optional. just for developing.

	clientAnalytics, errCrClient := clientanalytics.NewClientAnalytics(
		"siteA",
		transportTCP,
	)
	if errCrClient != nil {
		fmt.Fprintf(
			piers.Writer,
			"error InitializeApp - create client analytics: %s\n",
			errCrClient.Error(),
		)

		piers.FuncExit(
			hxerrors.OSExitForInfrastructureIssues,
		)
	}

	return &App{
		transportHTTP: transportHTTP,
		transportWS:   transportWS,
		transportTCP:  transportTCP,

		serviceLogging:   serviceLogging,
		serviceAnalytics: serviceAnalytics,

		clientAnalytics: clientAnalytics,

		fnFreeResources: fnCloseLogging,

		Datacenter: dataCenter,

		portHTTP: params.ConfigPortHTTP,
	}
}
