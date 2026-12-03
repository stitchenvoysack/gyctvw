// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package models

type IchimokuCloud int

const (
	NeutralIchi IchimokuCloud = iota
	BullishIchi
	BearishIchi
)

func (i IchimokuCloud) String() string {
	switch i {
	case NeutralIchi:
		return "neutral"
	case BullishIchi:
		return "bullish"
	case BearishIchi:
		return "bearish"
	default:
		return "neutral"
	}
}
