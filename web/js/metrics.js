export class MetricsDashboard {
    constructor() {
        this.totalEl = document.getElementById('metric-total');
        this.aliveEl = document.getElementById('metric-alive');
        this.suspectEl = document.getElementById('metric-suspect');
        this.deadEl = document.getElementById('metric-dead');
        this.mpsEl = document.getElementById('metric-mps');

        this.counts = { total: 0, alive: 0, suspect: 0, dead: 0 };
        this.nodeStates = new Map();
        this.messageTimestamps = [];
        this.mpsInterval = setInterval(() => this.updateMPS(), 1000);
    }

    recordMessage() {
        this.messageTimestamps.push(Date.now());
    }

    updateMPS() {
        const now = Date.now();
        const window = 5000;
        this.messageTimestamps = this.messageTimestamps.filter(t => now - t < window);
        const mps = Math.round(this.messageTimestamps.length / (window / 1000));
        if (this.mpsEl) this.mpsEl.textContent = mps;
    }

    updateNode(id, state) {
        this.nodeStates.set(id, state);
        this.recalculate();
    }

    removeNode(id) {
        this.nodeStates.delete(id);
        this.recalculate();
    }

    recalculate() {
        let alive = 0, suspect = 0, dead = 0;
        for (const state of this.nodeStates.values()) {
            if (state === 'alive') alive++;
            else if (state === 'suspect') suspect++;
            else if (state === 'dead') dead++;
        }

        this.counts = { total: this.nodeStates.size, alive, suspect, dead };

        if (this.totalEl) this.totalEl.textContent = this.counts.total;
        if (this.aliveEl) this.aliveEl.textContent = alive;
        if (this.suspectEl) this.suspectEl.textContent = suspect;
        if (this.deadEl) this.deadEl.textContent = dead;
    }

    clear() {
        this.nodeStates.clear();
        this.recalculate();
    }
}
