export class ControlPanel {
    constructor(sendCommand, graph) {
        this.sendCommand = sendCommand;
        this.graph = graph;
        this.nodes = new Map();

        this.setupButtons();
        this.setupSpeedSlider();
    }

    setupButtons() {
        document.getElementById('btn-add-node')?.addEventListener('click', () => {
            this.sendCommand({ action: 'add_node', params: {} });
        });

        document.getElementById('btn-add-nodes')?.addEventListener('click', () => {
            const count = parseInt(document.getElementById('input-add-count')?.value || '3');
            this.sendCommand({ action: 'add_nodes', params: { count } });
        });

        document.getElementById('btn-stop-all')?.addEventListener('click', () => {
            this.sendCommand({ action: 'stop', params: {} });
            this.nodes.clear();
            this.updateNodeList();
            this.updatePartitionSelects();
        });

        document.getElementById('btn-partition')?.addEventListener('click', () => {
            const selA = document.getElementById('partition-a');
            const selB = document.getElementById('partition-b');
            const groupA = Array.from(selA?.selectedOptions || []).map(o => o.value);
            const groupB = Array.from(selB?.selectedOptions || []).map(o => o.value);
            if (groupA.length && groupB.length) {
                this.sendCommand({ action: 'partition', params: { group_a: groupA, group_b: groupB } });
            }
        });

        document.getElementById('btn-heal')?.addEventListener('click', () => {
            this.sendCommand({ action: 'heal', params: {} });
        });
    }

    setupSpeedSlider() {
        const slider = document.getElementById('speed-slider');
        const label = document.getElementById('speed-label');

        slider?.addEventListener('input', () => {
            const val = parseInt(slider.value);
            const display = (val / 100).toFixed(1);
            label.textContent = `${display}x`;
            this.sendCommand({ action: 'set_speed', params: { multiplier: val } });
        });
    }

    updateNode(id, state) {
        this.nodes.set(id, state);
        this.updateNodeList();
        this.updatePartitionSelects();
    }

    removeNode(id) {
        this.nodes.delete(id);
        this.updateNodeList();
        this.updatePartitionSelects();
    }

    updateNodeList() {
        const container = document.getElementById('node-list');
        if (!container) return;

        container.innerHTML = '';
        const sorted = Array.from(this.nodes.entries()).sort((a, b) => a[0].localeCompare(b[0]));

        for (const [id, state] of sorted) {
            const item = document.createElement('div');
            item.className = 'node-item';
            item.innerHTML = `
                <span class="node-id">
                    <span class="node-dot ${state}"></span>
                    ${id}
                </span>
                <button class="btn btn-danger btn-sm" data-node="${id}">Kill</button>
            `;
            item.querySelector('button').addEventListener('click', () => {
                this.sendCommand({ action: 'kill_node', params: { id } });
            });
            container.appendChild(item);
        }
    }

    updatePartitionSelects() {
        const selA = document.getElementById('partition-a');
        const selB = document.getElementById('partition-b');
        if (!selA || !selB) return;

        const aliveNodes = Array.from(this.nodes.entries())
            .filter(([, state]) => state === 'alive')
            .map(([id]) => id)
            .sort();

        [selA, selB].forEach(sel => {
            const selected = new Set(Array.from(sel.selectedOptions).map(o => o.value));
            sel.innerHTML = '';
            aliveNodes.forEach(id => {
                const opt = document.createElement('option');
                opt.value = id;
                opt.textContent = id;
                if (selected.has(id)) opt.selected = true;
                sel.appendChild(opt);
            });
        });
    }
}
