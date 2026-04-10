export class Timeline {
    constructor(container) {
        this.container = container;
        this.entries = [];
        this.maxEntries = 200;
        this.showPing = true;
        this.showState = true;

        this.setupFilters();
    }

    setupFilters() {
        const filterPing = document.getElementById('filter-ping');
        const filterState = document.getElementById('filter-state');

        filterPing?.addEventListener('change', (e) => {
            this.showPing = e.target.checked;
            this.updateVisibility();
        });

        filterState?.addEventListener('change', (e) => {
            this.showState = e.target.checked;
            this.updateVisibility();
        });
    }

    addEvent(event) {
        const entry = this.createEntry(event);
        if (!entry) return;

        this.container.appendChild(entry);
        this.entries.push(entry);

        while (this.entries.length > this.maxEntries) {
            const old = this.entries.shift();
            old.remove();
        }

        this.container.scrollTop = this.container.scrollHeight;
    }

    createEntry(event) {
        const el = document.createElement('div');
        el.className = 'timeline-entry';

        const isPingType = ['ping', 'ack', 'ping_req'].includes(event.type);
        const isStateType = ['node_join', 'node_leave', 'node_suspect', 'node_dead', 'node_alive'].includes(event.type);

        if (isPingType) {
            el.classList.add('dim');
            el.dataset.category = 'ping';
            if (!this.showPing) el.style.display = 'none';
        }
        if (isStateType) {
            el.dataset.category = 'state';
            if (!this.showState) el.style.display = 'none';
        }

        const ts = new Date(event.timestamp);
        const timeStr = ts.toLocaleTimeString('en-US', {
            hour12: false,
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
            fractionalSecondDigits: 3,
        });

        const dotClass = this.getDotClass(event.type);
        const text = this.formatEvent(event);

        el.innerHTML = `
            <span class="timeline-ts">${timeStr}</span>
            <span class="timeline-dot ${dotClass}"></span>
            <span class="timeline-text">${text}</span>
        `;

        return el;
    }

    getDotClass(type) {
        const map = {
            'node_join': 'join',
            'node_leave': 'leave',
            'node_suspect': 'suspect',
            'node_dead': 'dead',
            'node_alive': 'alive',
            'ping': 'ping',
            'ping_req': 'ping_req',
            'ack': 'ack',
            'partition': 'partition',
            'heal': 'heal',
        };
        return map[type] || '';
    }

    formatEvent(event) {
        const src = event.source_id || '';
        const tgt = event.target_id || '';

        switch (event.type) {
            case 'node_join':
                return `<strong>${src}</strong> joined the cluster`;
            case 'node_leave':
                return `<strong>${src}</strong> left the cluster`;
            case 'node_suspect':
                return `<strong>${src}</strong> suspects <strong>${tgt}</strong>`;
            case 'node_dead':
                return `<strong>${src}</strong> declares <strong>${tgt}</strong> dead`;
            case 'node_alive':
                return event.data?.refutation
                    ? `<strong>${src}</strong> refutes suspicion (incarnation ${event.data.incarnation})`
                    : `<strong>${src}</strong> confirms <strong>${tgt}</strong> alive`;
            case 'ping':
                return `${src} → ${tgt} ping`;
            case 'ping_req':
                return `${src} → ${event.data?.via || tgt} ping-req for ${event.data?.target || tgt}`;
            case 'ack':
                return `${src} → ${tgt} ack`;
            case 'partition':
                return `Network partition created`;
            case 'heal':
                return `Network partition healed`;
            default:
                return `${event.type}: ${src} → ${tgt}`;
        }
    }

    updateVisibility() {
        this.entries.forEach(entry => {
            const cat = entry.dataset.category;
            if (cat === 'ping') {
                entry.style.display = this.showPing ? '' : 'none';
            } else if (cat === 'state') {
                entry.style.display = this.showState ? '' : 'none';
            }
        });
    }
}
