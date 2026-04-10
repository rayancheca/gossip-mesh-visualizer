package swim

type NodeState int

const (
	StateAlive NodeState = iota
	StateSuspect
	StateDead
	StateLeft
)

func (s NodeState) String() string {
	switch s {
	case StateAlive:
		return "alive"
	case StateSuspect:
		return "suspect"
	case StateDead:
		return "dead"
	case StateLeft:
		return "left"
	default:
		return "unknown"
	}
}
