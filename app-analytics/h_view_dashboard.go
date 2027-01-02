package appanalytics

import (
	"fmt"
	"strconv"
	"time"

	"github.com/TudorHulban/hxgo/components/inputs"
	"github.com/TudorHulban/hxgo/dsl"
	"github.com/TudorHulban/hxgo/hx"
	"github.com/gofiber/fiber/v3"
	"github.com/tudorhulban/analytics77/domain/site"
	clientanalytics "github.com/tudorhulban/analytics77/shared/client-analytics"
	"github.com/tudorhulban/analytics77/templates/fragments"
	"github.com/tudorhulban/analytics77/templates/layouts"
)

type paramsTopBar struct {
	nowTime              time.Time
	defaultSiteToPresent site.SiteName
	sitesToPresent       []inputs.Option
	numberValues         int64
}

func topBar(params *paramsTopBar) *fragments.TopBar {
	return &fragments.TopBar{
		URLBtnToday: WSRouteToday,
		URLBtnSync:  WSRouteSync,

		SiteCombo: fragments.ComboSite{
			SelectedValue: params.defaultSiteToPresent,
			Status:        "Active",

			OptionsSite: params.sitesToPresent,

			Action: hx.Action{
				Method:   hx.HXGET,
				Endpoint: WSRouteSync,

				Sends: []string{
					fragments.IDSelectMonth,
					fragments.IDSelectDay,
					fragments.IDSelectHour,
				},
			},
		},

		PeriodToggler: fragments.PeriodToggle{
			ShowMonth: true,
			ShowDay:   true,
			ShowHour:  true,
		},

		SelectMonth: fragments.NewComboSelectMonth(
			params.nowTime,

			_DefaultMonthsBehind,
			_DefaultMonthsAhead,
		),
		SelectDay: fragments.NewComboSelectDay(
			params.nowTime,

			_DefaultDaysBehind,
			_DefaultDaysAhead,
		),
		SelectHour: fragments.NewComboSelectHour(
			params.nowTime,

			_DefaultHoursBehind,
			_DefaultHoursAhead,
		),

		CounterRecords: fragments.Counter{
			CSSDivClass: "records-counter",
			SpanID:      _CSSIdCounterRecordsValue,

			FAwesomeIcon: "fa-database",
			Label:        strconv.Itoa(int(params.numberValues)),
		},
	}
}

func (a *App) handlerPage(c fiber.Ctx) error {
	now := time.Now()

	// fmt.Println(
	// 	"ip:",
	// 	c.IP(),
	// )

	// fmt.Println(
	// 	"headers:",
	// 	c.GetHeaders(),
	// )

	go a.clientAnalytics.RequestFrom(
		&clientanalytics.ParamsRequest{
			IPRaw: c.IP(),
			Slug:  "/",

			Header: c.GetHeaders(),
		},
	)

	siteNames := a.Datacenter.GetSiteNames()

	a.serviceLogging.Logger.Debugf(
		"handlerPage - number of siteNames:",
		len(siteNames),
	)

	inputOptions := make([]inputs.Option, len(siteNames))

	for ix, siteName := range siteNames {
		inputOptions[ix] = inputs.Option{
			Value: string(siteName),
			Label: string(siteName),
		}
	}

	c.Set("Content-Type", "text/html")

	defaultSiteRegistry, exists := a.Datacenter.GetRegistry(a.Datacenter.DefaultSiteToPresent)
	if !exists {
		p := layouts.Page{
			Title:       "Dashboard",
			Description: "page description",
			Language:    _PageLanguageEnglish,

			Body: []dsl.Node{
				layouts.LayoutMobile(
					dsl.Div(
						dsl.AttrClass("page active"),
						dsl.AttrID("analytics-page"),

						topBar(
							&paramsTopBar{
								defaultSiteToPresent: a.Datacenter.DefaultSiteToPresent,
								sitesToPresent:       inputOptions,
								nowTime:              now,
							},
						).
							Build(),
					),
				),
			},
		}

		return c.Send(dsl.RenderFast(p.Build()))
	}

	topN, errRetrieveTopN := a.serviceAnalytics.TopNForMonth(
		a.Datacenter.DefaultSiteToPresent,
		uint8(defaultSiteRegistry.CalendarMonthCurrentNumber.Load()), //nolint:gosec
	)
	if errRetrieveTopN != nil {
		// TODO: handle error.
		fmt.Println(errRetrieveTopN)
	}

	h := fragments.MetricsContainer{
		CSSID: "metricsContainer",
		Cards: []fragments.MetricCard{
			{
				Title:        "Top IPs",
				FAwesomeIcon: "fa-network-wired",
				CSSID:        _CSSIDCard01,

				Metrics: topN.IPs.AsMetrics(),
			},
			{
				Title:        "Top Countries",
				FAwesomeIcon: "fa-globe",
				CSSID:        _CSSIDCard02,

				Metrics: topN.Countries.AsMetrics(),
			},
			{
				Title:        "Top Cities",
				FAwesomeIcon: "fa-city",
				CSSID:        _CSSIDCard02,

				Metrics: topN.Cities.AsMetrics(),
			},
			{
				Title:        "Top ASN",
				FAwesomeIcon: "fa-cloud",
				CSSID:        _CSSIDCard02,

				Metrics: topN.ASN.AsMetrics(),
			},
			{
				Title:        "Top OSs",
				FAwesomeIcon: "fa-laptop",
				CSSID:        _CSSIDCard02,

				Metrics: topN.OS.AsMetrics(),
			},
			{
				Title:        "Top Browsers",
				FAwesomeIcon: "fa-chrome",
				CSSID:        _CSSIDCard02,

				Metrics: topN.Browsers.AsMetrics(),
			},
			{
				Title:        "Top URLs",
				FAwesomeIcon: "fa-link",
				CSSID:        _CSSIDCard02,

				Metrics: topN.URL.AsMetrics(),
			},
		},
	}

	p := layouts.Page{
		Title:       "Dashboard",
		Description: "page description",
		Language:    _PageLanguageEnglish,

		Body: []dsl.Node{
			layouts.LayoutMobile(
				dsl.Div(
					dsl.AttrClass("page active"),
					dsl.AttrID("analytics-page"),

					topBar(
						&paramsTopBar{
							defaultSiteToPresent: a.Datacenter.DefaultSiteToPresent,
							sitesToPresent:       inputOptions,
							nowTime:              now,
							numberValues:         topN.IPs.NumberValues(),
						},
					).
						Build(),

					h.Build(),
				),
			),
		},
	}

	content := dsl.RenderFast(p.Build())

	// fmt.Println(string(content))

	return c.Send(
		content,
	)
}
