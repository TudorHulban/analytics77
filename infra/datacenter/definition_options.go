package datacenter

import "time"

type Option func(*DataCenter)

func WithTimeNowUTC() Option {
	return func(item *DataCenter) {
		item.defaultTimeNow = func() time.Time {
			return time.Now().UTC()
		}
	}
}
