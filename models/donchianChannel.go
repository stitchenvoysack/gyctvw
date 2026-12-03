// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package models

type DonchianChannel int

const (
	NeutralChannel DonchianChannel = iota
	RangeChannel
	BreakoutChannel
	MixedChannel
)

func (d DonchianChannel) String() string {
	switch d {
	case NeutralChannel:
		return "neutral"
	case RangeChannel:
		return "range"
	case BreakoutChannel:
		return "breakout"
	case MixedChannel:
		return "mixed"
	default:
		return "mixed"
	}
}
