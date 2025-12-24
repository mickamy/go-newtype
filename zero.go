package newtype

// ZeroMode defines how zero values are treated.
type ZeroMode interface {
	isZeroMode()
	allowZero() bool
}

type Required struct{}

func (Required) isZeroMode()     {}
func (Required) allowZero() bool { return false }

type Optional struct{}

func (Optional) isZeroMode()     {}
func (Optional) allowZero() bool { return true }
