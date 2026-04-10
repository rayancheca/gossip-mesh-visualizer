package server

import (
	"encoding/json"
	"time"

	"github.com/rayancheca/gossip-mesh-visualizer/pkg/events"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/network"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/swim"
)

type Command struct {
	Action string         `json:"action"`
	Params map[string]any `json:"params,omitempty"`
}

type CommandHandler struct {
	cluster  *swim.Cluster
	network  *network.VirtualNetwork
	eventBus *events.EventBus
}

func NewCommandHandler(cluster *swim.Cluster, net *network.VirtualNetwork, eventBus *events.EventBus) *CommandHandler {
	return &CommandHandler{
		cluster:  cluster,
		network:  net,
		eventBus: eventBus,
	}
}

func (ch *CommandHandler) Handle(data []byte) ([]byte, error) {
	var cmd Command
	if err := json.Unmarshal(data, &cmd); err != nil {
		return json.Marshal(map[string]string{"error": "invalid command"})
	}

	switch cmd.Action {
	case "add_node":
		id := ""
		if v, ok := cmd.Params["id"].(string); ok {
			id = v
		}
		nodeID := ch.cluster.AddNode(id)
		return json.Marshal(map[string]string{"status": "ok", "node_id": nodeID})

	case "add_nodes":
		count := 1
		if v, ok := cmd.Params["count"].(float64); ok {
			count = int(v)
		}
		ids := make([]string, 0, count)
		for i := 0; i < count; i++ {
			ids = append(ids, ch.cluster.AddNode(""))
		}
		return json.Marshal(map[string]any{"status": "ok", "node_ids": ids})

	case "kill_node":
		id, ok := cmd.Params["id"].(string)
		if !ok {
			return json.Marshal(map[string]string{"error": "missing node id"})
		}
		ch.cluster.KillNode(id)
		return json.Marshal(map[string]string{"status": "ok"})

	case "remove_node":
		id, ok := cmd.Params["id"].(string)
		if !ok {
			return json.Marshal(map[string]string{"error": "missing node id"})
		}
		ch.cluster.RemoveNode(id)
		return json.Marshal(map[string]string{"status": "ok"})

	case "partition":
		groupA := toStringSlice(cmd.Params["group_a"])
		groupB := toStringSlice(cmd.Params["group_b"])
		ch.network.CreatePartition(groupA, groupB)
		ch.eventBus.Publish(events.Event{
			Type:      events.EventPartition,
			Data:      map[string]any{"group_a": groupA, "group_b": groupB},
			Timestamp: time.Now(),
		})
		return json.Marshal(map[string]string{"status": "ok"})

	case "heal":
		ch.network.HealPartitions()
		ch.eventBus.Publish(events.Event{
			Type:      events.EventHeal,
			Timestamp: time.Now(),
		})
		return json.Marshal(map[string]string{"status": "ok"})

	case "get_state":
		state := ch.cluster.GetState()
		return json.Marshal(map[string]any{"status": "ok", "nodes": state})

	case "set_speed":
		if v, ok := cmd.Params["multiplier"].(float64); ok {
			ch.cluster.SetSpeedMultiplier(int64(v))
		}
		return json.Marshal(map[string]string{"status": "ok"})

	case "stop":
		ch.cluster.StopAll()
		return json.Marshal(map[string]string{"status": "ok"})

	default:
		return json.Marshal(map[string]string{"error": "unknown action"})
	}
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			result = append(result, s)
		}
	}
	return result
}
