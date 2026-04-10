package events

import "time"

const (
	EventNodeJoin    = "node_join"
	EventNodeLeave   = "node_leave"
	EventNodeSuspect = "node_suspect"
	EventNodeDead    = "node_dead"
	EventNodeAlive   = "node_alive"
	EventPing        = "ping"
	EventPingReq     = "ping_req"
	EventAck         = "ack"
	EventPartition   = "partition"
	EventHeal        = "heal"
	EventStateSync   = "state_sync"
)

type Event struct {
	Type      string            `json:"type"`
	SourceID  string            `json:"source_id"`
	TargetID  string            `json:"target_id,omitempty"`
	Data      map[string]any    `json:"data,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}
