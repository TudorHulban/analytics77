package appanalytics

import (
	"fmt"
	"time"

	"github.com/TudorHulban/hxgo/components/inputs"
	"github.com/TudorHulban/hxgo/dsl"
	"github.com/gofiber/fiber/v3"
	"github.com/tudorhulban/analytics77/templates/fragments"
	"github.com/tudorhulban/analytics77/templates/layouts"
)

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

	errAnalytics := a.clientAnalytics.RequestFrom(
		c.IP(),
		c.GetHeaders(),
	)
	if errAnalytics != nil {
		fmt.Println(errAnalytics)
	}

	siteNames := a.datacenter.GetSiteNames()

	fmt.Println(
		"handlerPage - siteNames:",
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

	top := fragments.TopBar{
		URLBtnToday: WSRouteToday,
		URLBtnSync:  WSRouteSync,

		SiteCombo: fragments.ComboSite{
			Status:      "Active",
			OptionsSite: inputOptions,
		},

		PeriodToggler: fragments.PeriodToggle{
			ShowMonth: true,
			ShowDay:   true,
			ShowHour:  true,
		},

		SelectMonth: fragments.NewComboSelectMonth(
			now,
			_DefaultMonthsBehind,
			_DefaultMonthsAhead,
		),
		SelectDay: fragments.NewComboSelectDay(
			now,
			_DefaultDaysBehind,
			_DefaultDaysAhead,
		),
		SelectHour: fragments.NewComboSelectHour(
			now,
			_DefaultHoursBehind,
			_DefaultHoursAhead,
		),

		CounterRecords: fragments.Counter{
			CSSDivClass: "records-counter",
			SpanID:      _CSSIdCounterRecordsValue,

			FAwesomeIcon: "fa-database",
			Label:        "1777",
		},
	}

	defaultSiteRegistry, exists := a.datacenter.GetRegistry(a.datacenter.DefaultSiteToPresent)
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

						top.Build(),
					),
				),
			},
		}

		return c.Send(dsl.RenderFast(p.Build()))
	}

	fmt.Println(
		"handlerPage - active slot:",
		defaultSiteRegistry.GetActiveSlot().IsZero(),
	)

	topN, errRetrieveTopN := a.serviceAnalytics.TopNForMonth(
		a.datacenter.DefaultSiteToPresent,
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

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value 1",
				// 		Value: "55",
				// 	},
				// 	{
				// 		Name:  "Value 2",
				// 		Value: "35",
				// 	},
				// },
			},
			{
				Title:        "Top ASN",
				FAwesomeIcon: "fa-cloud",
				CSSID:        _CSSIDCard02,

				Metrics: topN.ASN.AsMetrics(),

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value A32",
				// 		Value: "15",
				// 	},
				// 	{
				// 		Name:  "Value B22",
				// 		Value: "3",
				// 	},
				// },
			},
			{
				Title:        "Top Countries",
				FAwesomeIcon: "fa-globe",
				CSSID:        _CSSIDCard02,

				Metrics: topN.Countries.AsMetrics(),

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value A54",
				// 		Value: "15",
				// 	},
				// 	{
				// 		Name:  "Value B34",
				// 		Value: "3",
				// 	},
				// },
			},
			{
				Title:        "Top Cities",
				FAwesomeIcon: "fa-city",
				CSSID:        _CSSIDCard02,

				Metrics: topN.Cities.AsMetrics(),

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value A89",
				// 		Value: "15",
				// 	},
				// 	{
				// 		Name:  "Value B3",
				// 		Value: "3",
				// 	},
				// },
			},
			{
				Title:        "Top URLs",
				FAwesomeIcon: "fa-link",
				CSSID:        _CSSIDCard02,

				Metrics: topN.URL.AsMetrics(),

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value A90",
				// 		Value: "15",
				// 	},
				// 	{
				// 		Name:  "Value B89",
				// 		Value: "3",
				// 	},
				// },
			},
			{
				Title:        "Top OSs",
				FAwesomeIcon: "fa-laptop",
				CSSID:        _CSSIDCard02,

				Metrics: topN.OS.AsMetrics(),

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value A",
				// 		Value: "15",
				// 	},
				// 	{
				// 		Name:  "Value B",
				// 		Value: "3",
				// 	},
				// },
			},
			{
				Title:        "Top Browsers",
				FAwesomeIcon: "fa-chrome",
				CSSID:        _CSSIDCard02,

				Metrics: topN.Browsers.AsMetrics(),

				// Metrics: []fragments.Metric{
				// 	{
				// 		Name:  "Value A",
				// 		Value: "15",
				// 	},
				// 	{
				// 		Name:  "Value B",
				// 		Value: "3",
				// 	},
				// },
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

					top.Build(),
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
