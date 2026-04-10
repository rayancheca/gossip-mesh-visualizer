import { ForceGraph } from './graph.js';
import { Timeline } from './timeline.js';
import { ControlPanel } from './controls.js';
import { MetricsDashboard } from './metrics.js';

class App {
    constructor() {
        this.ws = null;
        this.reconnectDelay = 1000;

        this.graph = new ForceGraph(
            document.getElementById('graph-svg'),
            document.getElementById('graph-container')
        );

        this.timeline = new Timeline(
            document.getElementById('timeline-entries')
        );

        this.metrics = new MetricsDashboard();

        this.controls = new ControlPanel(
            (cmd) => this.sendCommand(cmd),
            this.graph
        );

        this.connect();
    }

    connect() {
        const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
        this.ws = new WebSocket(`${protocol}//${location.host}/ws`);

        this.ws.onopen = () => {
            this.setConnectionStatus(true);
            this.reconnectDelay = 1000;
        };

        this.ws.onclose = () => {
            this.setConnectionStatus(false);
            setTimeout(() => this.connect(), this.reconnectDelay);
            this.reconnectDelay = Math.min(this.reconnectDelay * 1.5, 10000);
        };

        this.ws.onerror = () => {
            this.ws.close();
        };

        this.ws.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                this.handleMessage(data);
            } catch (e) {
                // ignore parse errors
            }
        };
    }

    handleMessage(data) {
        if (data.type === 'state_sync') {
            this.handleStateSync(data);
            return;
        }

        if (data.status) {
            this.handleCommandResponse(data);
            return;
        }

        this.handleEvent(data);
    }

    handleStateSync(data) {
        if (!data.nodes) return;
        for (const node of data.nodes) {
            this.graph.addNode(node.id, node.state);
            this.metrics.updateNode(node.id, node.state);
            this.controls.updateNode(node.id, node.state);
        }
    }

    handleEvent(event) {
        this.metrics.recordMessage();
        this.timeline.addEvent(event);

        switch (event.type) {
            case 'node_join':
                this.graph.addNode(event.source_id, 'alive');
                this.metrics.updateNode(event.source_id, 'alive');
                this.controls.updateNode(event.source_id, 'alive');
                break;

            case 'node_leave':
                this.graph.updateNodeState(event.source_id, 'left');
                this.metrics.updateNode(event.source_id, 'left');
                this.controls.updateNode(event.source_id, 'left');
                setTimeout(() => {
                    this.graph.removeNode(event.source_id);
                    this.metrics.removeNode(event.source_id);
                    this.controls.removeNode(event.source_id);
                }, 2000);
                break;

            case 'node_suspect':
                this.graph.updateNodeState(event.target_id, 'suspect');
                this.metrics.updateNode(event.target_id, 'suspect');
                this.controls.updateNode(event.target_id, 'suspect');
                break;

            case 'node_dead':
                this.graph.updateNodeState(event.target_id, 'dead');
                this.metrics.updateNode(event.target_id, 'dead');
                this.controls.updateNode(event.target_id, 'dead');
                break;

            case 'node_alive':
                const aliveId = event.target_id || event.source_id;
                this.graph.updateNodeState(aliveId, 'alive');
                this.metrics.updateNode(aliveId, 'alive');
                this.controls.updateNode(aliveId, 'alive');
                break;

            case 'ping':
                this.graph.addCommunication(event.source_id, event.target_id, 'ping');
                break;

            case 'ack':
                this.graph.addCommunication(event.source_id, event.target_id, 'ack');
                break;

            case 'ping_req':
                if (event.data?.via) {
                    this.graph.addCommunication(event.source_id, event.data.via, 'ping_req');
                }
                break;
        }
    }

    handleCommandResponse(data) {
        if (data.node_ids) {
            // Nodes will appear via events
        }
    }

    sendCommand(cmd) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify(cmd));
        }
    }

    setConnectionStatus(connected) {
        const dot = document.getElementById('status-dot');
        const text = document.getElementById('status-text');
        if (dot) dot.className = connected ? 'status-dot connected' : 'status-dot';
        if (text) text.textContent = connected ? 'Connected' : 'Disconnected';
    }
}

window.addEventListener('DOMContentLoaded', () => {
    new App();
});
