// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package models

import "time"

type CandleStick struct {
	Timestamp time.Time

	Open float64

	High float64

	Low float64

	Close float64

	Volume float64
}
