package network

import (
	"math/rand"
	"sync"
	"time"

	"github.com/rayancheca/gossip-mesh-visualizer/pkg/swim"
)

type VirtualNetwork struct {
	nodes    map[string]chan swim.Message
	latency  time.Duration
	jitter   time.Duration
	lossRate float64
	mu       sync.RWMutex

	partitions []partition
	partMu     sync.RWMutex
}

func NewVirtualNetwork(latency, jitter time.Duration, lossRate float64) *VirtualNetwork {
	return &VirtualNetwork{
		nodes:    make(map[string]chan swim.Message),
		latency:  latency,
		jitter:   jitter,
		lossRate: lossRate,
	}
}

func (vn *VirtualNetwork) Register(nodeID string) chan swim.Message {
	vn.mu.Lock()
	defer vn.mu.Unlock()
	ch := make(chan swim.Message, 64)
	vn.nodes[nodeID] = ch
	return ch
}

func (vn *VirtualNetwork) Deregister(nodeID string) {
	vn.mu.Lock()
	defer vn.mu.Unlock()
	if ch, ok := vn.nodes[nodeID]; ok {
		close(ch)
		delete(vn.nodes, nodeID)
	}
}

func (vn *VirtualNetwork) Send(from, to string, msg swim.Message) {
	if rand.Float64() < vn.lossRate {
		return
	}

	if !vn.CanReach(from, to) {
		return
	}

	vn.mu.RLock()
	ch, ok := vn.nodes[to]
	vn.mu.RUnlock()
	if !ok {
		return
	}

	delay := vn.latency
	if vn.jitter > 0 {
		delay += time.Duration(rand.Int63n(int64(vn.jitter)))
	}

	go func() {
		time.Sleep(delay)
		select {
		case ch <- msg:
		default:
		}
	}()
}

func (vn *VirtualNetwork) SetLatency(d time.Duration) {
	vn.mu.Lock()
	defer vn.mu.Unlock()
	vn.latency = d
}

func (vn *VirtualNetwork) SetJitter(d time.Duration) {
	vn.mu.Lock()
	defer vn.mu.Unlock()
	vn.jitter = d
}

func (vn *VirtualNetwork) SetLossRate(rate float64) {
	vn.mu.Lock()
	defer vn.mu.Unlock()
	vn.lossRate = rate
}

func (vn *VirtualNetwork) NodeIDs() []string {
	vn.mu.RLock()
	defer vn.mu.RUnlock()
	ids := make([]string, 0, len(vn.nodes))
	for id := range vn.nodes {
		ids = append(ids, id)
	}
	return ids
}
