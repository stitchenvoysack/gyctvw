// free signals: https://194-242-56-10.sslip.io/m/gh
package models

type VolumeProfile int

const (
	BalancedProfile VolumeProfile = iota
	UnbalancedProfile
)
