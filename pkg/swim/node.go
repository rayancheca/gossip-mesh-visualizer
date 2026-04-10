package swim

import (
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rayancheca/gossip-mesh-visualizer/pkg/events"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/network"
)

type MemberInfo struct {
	State       NodeState
	Incarnation uint64
}

type Config struct {
	ProtocolPeriod    time.Duration
	PingTimeout       time.Duration
	SuspicionTimeout  time.Duration
	IndirectPingCount int
}

func DefaultConfig() Config {
	return Config{
		ProtocolPeriod:    500 * time.Millisecond,
		PingTimeout:       200 * time.Millisecond,
		SuspicionTimeout:  1500 * time.Millisecond,
		IndirectPingCount: 3,
	}
}

type pendingAck struct {
	timer  *time.Timer
	doneCh chan struct{}
}

type Node struct {
	ID          string
	State       NodeState
	Incarnation uint64

	config  Config
	network *network.VirtualNetwork
	recvCh  chan any
	eventCh chan events.Event
	stopCh  chan struct{}
	stopped atomic.Bool

	members   map[string]*MemberInfo
	membersMu sync.RWMutex

	seqNo     atomic.Uint64
	pendingMu sync.Mutex
	pending   map[uint64]*pendingAck

	suspicionTimers   map[string]*time.Timer
	suspicionTimersMu sync.Mutex

	speedMultiplier atomic.Int64
}

func NewNode(id string, net *network.VirtualNetwork, eventCh chan events.Event, config Config) *Node {
	n := &Node{
		ID:              id,
		State:           StateAlive,
		Incarnation:     1,
		config:          config,
		network:         net,
		eventCh:         eventCh,
		stopCh:          make(chan struct{}),
		members:         make(map[string]*MemberInfo),
		pending:         make(map[uint64]*pendingAck),
		suspicionTimers: make(map[string]*time.Timer),
	}
	n.speedMultiplier.Store(100)
	n.recvCh = net.Register(id)
	return n
}

func (n *Node) Start() {
	go n.protocolLoop()
	go n.receiveLoop()
}

func (n *Node) Stop() {
	if n.stopped.CompareAndSwap(false, true) {
		close(n.stopCh)
		n.network.Deregister(n.ID)
	}
}

func (n *Node) SetSpeedMultiplier(pct int64) {
	n.speedMultiplier.Store(pct)
}

func (n *Node) scaledDuration(d time.Duration) time.Duration {
	pct := n.speedMultiplier.Load()
	if pct <= 0 {
		pct = 100
	}
	return time.Duration(int64(d) * 100 / pct)
}

func (n *Node) AddMember(id string, state NodeState) {
	n.membersMu.Lock()
	defer n.membersMu.Unlock()
	if id == n.ID {
		return
	}
	n.members[id] = &MemberInfo{State: state, Incarnation: 0}
}

func (n *Node) GetMembers() map[string]MemberInfo {
	n.membersMu.RLock()
	defer n.membersMu.RUnlock()
	result := make(map[string]MemberInfo, len(n.members))
	for k, v := range n.members {
		result[k] = *v
	}
	return result
}

func (n *Node) protocolLoop() {
	for {
		period := n.scaledDuration(n.config.ProtocolPeriod)
		timer := time.NewTimer(period)
		select {
		case <-n.stopCh:
			timer.Stop()
			return
		case <-timer.C:
			n.doProtocolRound()
		}
	}
}

func (n *Node) doProtocolRound() {
	target := n.randomAliveOrSuspectMember()
	if target == "" {
		return
	}

	seq := n.seqNo.Add(1)
	acked := make(chan struct{}, 1)

	n.pendingMu.Lock()
	n.pending[seq] = &pendingAck{doneCh: acked}
	n.pendingMu.Unlock()

	msg := Message{
		Type:      MsgPing,
		SeqNo:     seq,
		SourceID:  n.ID,
		TargetID:  target,
		Updates:   n.buildGossipUpdates(),
		Timestamp: time.Now(),
	}
	n.network.Send(n.ID, target, msg)
	n.emitEvent(events.EventPing, n.ID, target, nil)

	timeout := n.scaledDuration(n.config.PingTimeout)
	select {
	case <-acked:
		n.cleanupPending(seq)
		return
	case <-time.After(timeout):
		n.cleanupPending(seq)
	case <-n.stopCh:
		n.cleanupPending(seq)
		return
	}

	n.doIndirectPing(target)
}

func (n *Node) doIndirectPing(target string) {
	delegates := n.randomMembers(n.config.IndirectPingCount, target)
	if len(delegates) == 0 {
		n.markSuspect(target)
		return
	}

	seq := n.seqNo.Add(1)
	acked := make(chan struct{}, 1)

	n.pendingMu.Lock()
	n.pending[seq] = &pendingAck{doneCh: acked}
	n.pendingMu.Unlock()

	for _, d := range delegates {
		msg := Message{
			Type:      MsgPingReq,
			SeqNo:     seq,
			SourceID:  n.ID,
			TargetID:  target,
			Timestamp: time.Now(),
		}
		n.network.Send(n.ID, d, msg)
		n.emitEvent(events.EventPingReq, n.ID, d, map[string]any{"via": d, "target": target})
	}

	timeout := n.scaledDuration(n.config.PingTimeout)
	select {
	case <-acked:
		n.cleanupPending(seq)
		return
	case <-time.After(timeout):
		n.cleanupPending(seq)
		n.markSuspect(target)
	case <-n.stopCh:
		n.cleanupPending(seq)
	}
}

func (n *Node) receiveLoop() {
	for {
		select {
		case <-n.stopCh:
			return
		case raw, ok := <-n.recvCh:
			if !ok {
				return
			}
			if msg, ok := raw.(Message); ok {
				n.handleMessage(msg)
			}
		}
	}
}

func (n *Node) handleMessage(msg Message) {
	n.processGossipUpdates(msg.Updates)

	switch msg.Type {
	case MsgPing:
		ack := Message{
			Type:      MsgAck,
			SeqNo:     msg.SeqNo,
			SourceID:  n.ID,
			TargetID:  msg.SourceID,
			Updates:   n.buildGossipUpdates(),
			Timestamp: time.Now(),
		}
		n.network.Send(n.ID, msg.SourceID, ack)
		n.emitEvent(events.EventAck, n.ID, msg.SourceID, nil)

	case MsgPingReq:
		innerSeq := n.seqNo.Add(1)
		innerAcked := make(chan struct{}, 1)

		n.pendingMu.Lock()
		n.pending[innerSeq] = &pendingAck{doneCh: innerAcked}
		n.pendingMu.Unlock()

		ping := Message{
			Type:      MsgPing,
			SeqNo:     innerSeq,
			SourceID:  n.ID,
			TargetID:  msg.TargetID,
			Timestamp: time.Now(),
		}
		n.network.Send(n.ID, msg.TargetID, ping)

		go func() {
			timeout := n.scaledDuration(n.config.PingTimeout)
			select {
			case <-innerAcked:
				n.cleanupPending(innerSeq)
				relay := Message{
					Type:      MsgAck,
					SeqNo:     msg.SeqNo,
					SourceID:  n.ID,
					TargetID:  msg.SourceID,
					Timestamp: time.Now(),
				}
				n.network.Send(n.ID, msg.SourceID, relay)
			case <-time.After(timeout):
				n.cleanupPending(innerSeq)
			case <-n.stopCh:
				n.cleanupPending(innerSeq)
			}
		}()

	case MsgAck:
		n.pendingMu.Lock()
		if p, ok := n.pending[msg.SeqNo]; ok {
			select {
			case p.doneCh <- struct{}{}:
			default:
			}
		}
		n.pendingMu.Unlock()

	case MsgSuspect:
		// Handled via gossip updates
	case MsgAlive:
		// Handled via gossip updates
	case MsgDead:
		// Handled via gossip updates
	}
}

func (n *Node) markSuspect(nodeID string) {
	n.membersMu.Lock()
	info, ok := n.members[nodeID]
	if !ok || info.State == StateDead || info.State == StateLeft {
		n.membersMu.Unlock()
		return
	}
	if info.State == StateSuspect {
		n.membersMu.Unlock()
		return
	}
	info.State = StateSuspect
	n.membersMu.Unlock()

	n.emitEvent(events.EventNodeSuspect, n.ID, nodeID, nil)
	n.startSuspicionTimer(nodeID)
}

func (n *Node) startSuspicionTimer(nodeID string) {
	n.suspicionTimersMu.Lock()
	defer n.suspicionTimersMu.Unlock()

	if t, ok := n.suspicionTimers[nodeID]; ok {
		t.Stop()
	}

	timeout := n.scaledDuration(n.config.SuspicionTimeout)
	n.suspicionTimers[nodeID] = time.AfterFunc(timeout, func() {
		n.markDead(nodeID)
	})
}

func (n *Node) markDead(nodeID string) {
	n.membersMu.Lock()
	info, ok := n.members[nodeID]
	if !ok || info.State == StateDead || info.State == StateLeft {
		n.membersMu.Unlock()
		return
	}
	info.State = StateDead
	n.membersMu.Unlock()

	n.emitEvent(events.EventNodeDead, n.ID, nodeID, nil)
}

func (n *Node) processGossipUpdates(updates []GossipUpdate) {
	for _, u := range updates {
		if u.NodeID == n.ID {
			if u.State == StateSuspect && u.Incarnation <= n.Incarnation {
				n.Incarnation++
				n.emitEvent(events.EventNodeAlive, n.ID, n.ID, map[string]any{
					"incarnation": n.Incarnation,
					"refutation":  true,
				})
			}
			continue
		}

		n.membersMu.Lock()
		info, ok := n.members[u.NodeID]
		if !ok {
			n.members[u.NodeID] = &MemberInfo{State: u.State, Incarnation: u.Incarnation}
			n.membersMu.Unlock()
			continue
		}

		if u.Incarnation > info.Incarnation {
			info.Incarnation = u.Incarnation
			if info.State == StateSuspect && u.State == StateAlive {
				info.State = StateAlive
				n.suspicionTimersMu.Lock()
				if t, ok := n.suspicionTimers[u.NodeID]; ok {
					t.Stop()
					delete(n.suspicionTimers, u.NodeID)
				}
				n.suspicionTimersMu.Unlock()
				n.membersMu.Unlock()
				n.emitEvent(events.EventNodeAlive, n.ID, u.NodeID, nil)
				continue
			}
			info.State = u.State
		} else if u.Incarnation == info.Incarnation && u.State > info.State {
			info.State = u.State
		}
		n.membersMu.Unlock()
	}
}

func (n *Node) buildGossipUpdates() []GossipUpdate {
	n.membersMu.RLock()
	defer n.membersMu.RUnlock()

	updates := make([]GossipUpdate, 0, len(n.members)+1)
	updates = append(updates, GossipUpdate{
		NodeID:      n.ID,
		State:       StateAlive,
		Incarnation: n.Incarnation,
	})
	for id, info := range n.members {
		updates = append(updates, GossipUpdate{
			NodeID:      id,
			State:       info.State,
			Incarnation: info.Incarnation,
		})
	}
	return updates
}

func (n *Node) randomAliveOrSuspectMember() string {
	n.membersMu.RLock()
	defer n.membersMu.RUnlock()

	candidates := make([]string, 0)
	for id, info := range n.members {
		if info.State == StateAlive || info.State == StateSuspect {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	return candidates[rand.Intn(len(candidates))]
}

func (n *Node) randomMembers(count int, exclude string) []string {
	n.membersMu.RLock()
	defer n.membersMu.RUnlock()

	candidates := make([]string, 0)
	for id, info := range n.members {
		if id != exclude && (info.State == StateAlive || info.State == StateSuspect) {
			candidates = append(candidates, id)
		}
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	if count > len(candidates) {
		count = len(candidates)
	}
	return candidates[:count]
}

func (n *Node) cleanupPending(seq uint64) {
	n.pendingMu.Lock()
	delete(n.pending, seq)
	n.pendingMu.Unlock()
}

func (n *Node) emitEvent(eventType, sourceID, targetID string, data map[string]any) {
	evt := events.Event{
		Type:      eventType,
		SourceID:  sourceID,
		TargetID:  targetID,
		Data:      data,
		Timestamp: time.Now(),
	}
	select {
	case n.eventCh <- evt:
	default:
	}
}
