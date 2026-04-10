package swim

import "time"

type MessageType int

const (
	MsgPing MessageType = iota
	MsgPingReq
	MsgAck
	MsgSuspect
	MsgAlive
	MsgDead
	MsgLeave
)

func (m MessageType) String() string {
	switch m {
	case MsgPing:
		return "ping"
	case MsgPingReq:
		return "ping-req"
	case MsgAck:
		return "ack"
	case MsgSuspect:
		return "suspect"
	case MsgAlive:
		return "alive"
	case MsgDead:
		return "dead"
	case MsgLeave:
		return "leave"
	default:
		return "unknown"
	}
}

type GossipUpdate struct {
	NodeID      string    `json:"node_id"`
	State       NodeState `json:"state"`
	Incarnation uint64    `json:"incarnation"`
}

type Message struct {
	Type      MessageType    `json:"type"`
	SeqNo     uint64         `json:"seq_no"`
	SourceID  string         `json:"source_id"`
	TargetID  string         `json:"target_id"`
	Updates   []GossipUpdate `json:"updates,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}
