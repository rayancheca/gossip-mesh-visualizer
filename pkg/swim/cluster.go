package swim

import (
	"fmt"
	"sync"
	"time"

	"github.com/rayancheca/gossip-mesh-visualizer/pkg/events"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/network"
)

type ClusterConfig struct {
	ProtocolPeriod    time.Duration
	PingTimeout       time.Duration
	SuspicionTimeout  time.Duration
	IndirectPingCount int
	BaseLatency       time.Duration
	Jitter            time.Duration
}

func DefaultClusterConfig() ClusterConfig {
	return ClusterConfig{
		ProtocolPeriod:    500 * time.Millisecond,
		PingTimeout:       200 * time.Millisecond,
		SuspicionTimeout:  1500 * time.Millisecond,
		IndirectPingCount: 3,
		BaseLatency:       10 * time.Millisecond,
		Jitter:            5 * time.Millisecond,
	}
}

type NodeSnapshot struct {
	ID          string    `json:"id"`
	State       string    `json:"state"`
	Incarnation uint64    `json:"incarnation"`
	Members     int       `json:"members"`
}

type Cluster struct {
	nodes   map[string]*Node
	network *network.VirtualNetwork
	eventCh chan events.Event
	config  ClusterConfig
	mu      sync.RWMutex
	nextID  int
}

func NewCluster(net *network.VirtualNetwork, eventCh chan events.Event, config ClusterConfig) *Cluster {
	return &Cluster{
		nodes:   make(map[string]*Node),
		network: net,
		eventCh: eventCh,
		config:  config,
	}
}

func (c *Cluster) AddNode(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if id == "" {
		c.nextID++
		id = fmt.Sprintf("node-%03d", c.nextID)
	}

	if _, exists := c.nodes[id]; exists {
		return id
	}

	nodeConfig := Config{
		ProtocolPeriod:    c.config.ProtocolPeriod,
		PingTimeout:       c.config.PingTimeout,
		SuspicionTimeout:  c.config.SuspicionTimeout,
		IndirectPingCount: c.config.IndirectPingCount,
	}

	node := NewNode(id, c.network, c.eventCh, nodeConfig)

	for existingID, existingNode := range c.nodes {
		if existingNode.State == StateAlive {
			node.AddMember(existingID, StateAlive)
			existingNode.AddMember(id, StateAlive)
		}
	}

	c.nodes[id] = node
	node.Start()

	c.eventCh <- events.Event{
		Type:      events.EventNodeJoin,
		SourceID:  id,
		Timestamp: time.Now(),
	}

	return id
}

func (c *Cluster) RemoveNode(id string) {
	c.mu.Lock()
	node, ok := c.nodes[id]
	if !ok {
		c.mu.Unlock()
		return
	}
	delete(c.nodes, id)
	c.mu.Unlock()

	node.Stop()

	c.eventCh <- events.Event{
		Type:      events.EventNodeLeave,
		SourceID:  id,
		Timestamp: time.Now(),
	}
}

func (c *Cluster) KillNode(id string) {
	c.mu.Lock()
	node, ok := c.nodes[id]
	if !ok {
		c.mu.Unlock()
		return
	}
	delete(c.nodes, id)
	c.mu.Unlock()

	node.Stop()
}

func (c *Cluster) GetState() []NodeSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	snapshots := make([]NodeSnapshot, 0, len(c.nodes))
	for id, node := range c.nodes {
		snapshots = append(snapshots, NodeSnapshot{
			ID:          id,
			State:       node.State.String(),
			Incarnation: node.Incarnation,
			Members:     len(node.GetMembers()),
		})
	}
	return snapshots
}

func (c *Cluster) NodeCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.nodes)
}

func (c *Cluster) SetSpeedMultiplier(pct int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, node := range c.nodes {
		node.SetSpeedMultiplier(pct)
	}
}

func (c *Cluster) StopAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, node := range c.nodes {
		node.Stop()
	}
	c.nodes = make(map[string]*Node)
}
