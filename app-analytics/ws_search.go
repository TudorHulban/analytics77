package appanalytics

import (
	"fmt"
	"time"

	"github.com/TudorHulban/hxgo/dsl"
	"github.com/TudorHulban/hxgo/helpers/ws"
	"github.com/tudorhulban/analytics77/domain/metrics"
	"github.com/tudorhulban/analytics77/domain/site"
	"github.com/tudorhulban/analytics77/templates/fragments"
)

func (a *App) wsSearch(c *ws.Client, message *ws.WSMessage) {
	fmt.Println(
		"xxxxxxxxxxxxxxxxxxxxxxx",
		message,
	)
	//  Values:    daySelect=2027-01-02&hourSelect=15&monthSelect=2027-1&selectedOption=siteb

	topN, errRetrieveTopN := a.serviceAnalytics.TopNForMonth(
		site.SiteName(
			message.Values.Get("selectedOption"),
		),
		uint8(defaultSiteRegistry.CalendarMonthCurrentNumber.Load()), //nolint:gosec
	)
	if errRetrieveTopN != nil {
		// TODO: handle error.
		fmt.Println(errRetrieveTopN)
	}

	siteRegistry, exists := a.Datacenter.GetRegistry(
		site.SiteName(
			message.Values.Get("selectedOption"),
		),
	)
	if !exists {
		_ = c.SendString(
			ws.WrapResponses(
				message.RequestID,

				fragments.Counter{
					SpanID: _CSSIdCounterRecordsValue,
					Label:  "0",
				}.
					WSUpdateLabel(),
			),
		)
	}

	_ = c.SendString(
		ws.WrapResponses(
			message.RequestID,

			fragments.Counter{
				SpanID: _CSSIdCounterRecordsValue,
				Label:  "77",
			}.
				WSUpdateLabel(),
		),
	)
}

func (*App) wsToday(c *ws.Client, message *ws.WSMessage) {
	_ = c.Send(
		ws.WrapByteResponses(
			message.RequestID,

			[]byte(
				fragments.Counter{
					SpanID: _CSSIdCounterRecordsValue,
					Label:  "77",
				}.
					WSUpdateLabel(),
			),

			dsl.RenderHX(
				fragments.NewComboSelectMonth(
					time.Now(),
					_DefaultMonthsBehind,
					_DefaultMonthsAhead,
				).
					Build(),

				fragments.NewComboSelectDay(
					time.Now(),
					_DefaultDaysBehind,
					_DefaultDaysAhead,
				).
					Build(),

				fragments.NewComboSelectHour(
					time.Now(),
					_DefaultDaysBehind,
					_DefaultDaysAhead,
				).
					Build(),
			),

			[]byte(
				fragments.MetricCard{
					CSSID: _CSSIDCard01,

					Metrics: []metrics.Metric{
						{
							Name:  "Value 11",
							Value: randomNumberString(1, 4),
						},
						{
							Name:  "Value 21",
							Value: randomNumberString(1, 4),
						},
					},
				}.
					WSUpdateEntries(),
			),

			[]byte(
				fragments.MetricCard{
					CSSID: _CSSIDCard02,

					Metrics: []metrics.Metric{
						{
							Name:  "Value A111",
							Value: randomNumberString(1, 4),
						},
						{
							Name:  "Value B111",
							Value: randomNumberString(1, 3),
						},
					},
				}.
					WSUpdateEntries(),
			),
		),
	)
}
