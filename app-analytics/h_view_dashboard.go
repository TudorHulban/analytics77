package appanalytics

import (
	"time"

	"github.com/TudorHulban/hxgo/components/inputs"
	"github.com/TudorHulban/hxgo/dsl"
	"github.com/gofiber/fiber/v3"
	"github.com/tudorhulban/analytics77/templates/fragments"
	"github.com/tudorhulban/analytics77/templates/layouts"
)

func (*App) handlerPage(c fiber.Ctx) error {
	now := time.Now()

	c.Set("Content-Type", "text/html")

	top := fragments.TopBar{
		URLBtnToday: WSRouteToday,
		URLBtnSync:  WSRouteSync,

		SiteCombo: fragments.ComboSite{
			Status: "Active",
			OptionsSite: []inputs.Option{
				{
					Value: "site1",
					Label: "🌐 example.com",
				},
				{
					Value: "site2",
					Label: "🛒 shop.example.com",
				},
			},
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

	h := fragments.MetricsContainer{
		CSSID: "metricsContainer",
		Cards: []fragments.MetricCard{
			{
				Title:        "Top IPs",
				FAwesomeIcon: "fa-network-wired",
				CSSID:        _CSSIDCard01,

				Metrics: []fragments.Metric{
					{
						Name:  "Value 1",
						Value: "55",
					},
					{
						Name:  "Value 2",
						Value: "35",
					},
				},
			},
			{
				Title:        "Top ASN",
				FAwesomeIcon: "fa-cloud",
				CSSID:        _CSSIDCard02,

				Metrics: []fragments.Metric{
					{
						Name:  "Value A32",
						Value: "15",
					},
					{
						Name:  "Value B22",
						Value: "3",
					},
				},
			},
			{
				Title:        "Top Countries",
				FAwesomeIcon: "fa-globe",
				CSSID:        _CSSIDCard02,

				Metrics: []fragments.Metric{
					{
						Name:  "Value A54",
						Value: "15",
					},
					{
						Name:  "Value B34",
						Value: "3",
					},
				},
			},
			{
				Title:        "Top Cities",
				FAwesomeIcon: "fa-city",
				CSSID:        _CSSIDCard02,

				Metrics: []fragments.Metric{
					{
						Name:  "Value A89",
						Value: "15",
					},
					{
						Name:  "Value B3",
						Value: "3",
					},
				},
			},
			{
				Title:        "Top URLs",
				FAwesomeIcon: "fa-link",
				CSSID:        _CSSIDCard02,

				Metrics: []fragments.Metric{
					{
						Name:  "Value A90",
						Value: "15",
					},
					{
						Name:  "Value B89",
						Value: "3",
					},
				},
			},
			{
				Title:        "Top OSs",
				FAwesomeIcon: "fa-laptop",
				CSSID:        _CSSIDCard02,

				Metrics: []fragments.Metric{
					{
						Name:  "Value A",
						Value: "15",
					},
					{
						Name:  "Value B",
						Value: "3",
					},
				},
			},
			{
				Title:        "Top Browsers",
				FAwesomeIcon: "fa-chrome",
				CSSID:        _CSSIDCard02,

				Metrics: []fragments.Metric{
					{
						Name:  "Value A",
						Value: "15",
					},
					{
						Name:  "Value B",
						Value: "3",
					},
				},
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
