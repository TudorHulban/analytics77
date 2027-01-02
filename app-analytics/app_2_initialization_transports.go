package appanalytics

import (
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

func InitializeTransportHTTPRoutes(app *App) {
	app.transportHTTP.Get(
		"/ws",
		websocket.New(app.transportWS.HandleWebSocket),
	)

	app.transportHTTP.Get(
		_RoutesHTTP,
		app.handlerPage,
	)

	// app.transportHTTP.Get(
	// 	WSRouteToday,
	// 	app.handlerSearch,
	// )
}

func InitializeTransportWS(app *App) {
	app.transportWS.Register(WSRouteLogin, app.wsLogger)
	app.transportWS.Register(WSRouteToday, app.wsToday)
	app.transportWS.Register(WSRouteSync, app.wsSearch)

	app.transportHTTP.Use(
		"/ws",
		func(c fiber.Ctx) error {
			if c.Get("Upgrade") == "websocket" {
				return c.Next()
			}

			return fiber.ErrUpgradeRequired
		},
	)
}
