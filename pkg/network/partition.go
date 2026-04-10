package network

type partition struct {
	groupA map[string]bool
	groupB map[string]bool
}

func (vn *VirtualNetwork) CreatePartition(groupA, groupB []string) {
	p := partition{
		groupA: make(map[string]bool),
		groupB: make(map[string]bool),
	}
	for _, id := range groupA {
		p.groupA[id] = true
	}
	for _, id := range groupB {
		p.groupB[id] = true
	}
	vn.partMu.Lock()
	vn.partitions = append(vn.partitions, p)
	vn.partMu.Unlock()
}

func (vn *VirtualNetwork) HealPartitions() {
	vn.partMu.Lock()
	vn.partitions = nil
	vn.partMu.Unlock()
}

func (vn *VirtualNetwork) CanReach(from, to string) bool {
	vn.partMu.RLock()
	defer vn.partMu.RUnlock()
	for _, p := range vn.partitions {
		if (p.groupA[from] && p.groupB[to]) || (p.groupB[from] && p.groupA[to]) {
			return false
		}
	}
	return true
}
