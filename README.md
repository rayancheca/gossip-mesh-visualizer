# Gossip Mesh Visualizer

**A real-time visualization engine for gossip protocol convergence across simulated distributed clusters**

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=flat&logo=docker)](Dockerfile)

![Gossip Mesh Visualizer](https://via.placeholder.com/800x400/0a0e17/00d4ff?text=Gossip+Mesh+Visualizer)

## The Problem

Gossip protocols like SWIM are the backbone of cluster membership in systems like HashiCorp Consul, Serf, and Memberlist. But they're notoriously hard to reason about — engineers debugging membership issues are stuck reading logs and guessing at convergence timing.

**Gossip Mesh Visualizer** lets you *see* the protocol in action. It runs a full SWIM protocol simulation and streams every state change to a browser-based force-directed graph in real time. Watch join cascades, failure detection, suspicion propagation, and convergence patterns unfold visually.

## Features

- **Full SWIM Protocol Simulation** — Periodic pings, indirect pings (ping-req), suspicion sub-protocol with incarnation numbers, configurable timeouts
- **Real-time Force-Directed Graph** — D3.js visualization with color-coded node states, animated message particles, zoom/pan, drag-to-rearrange
- **Chaos Engineering Controls** — Kill nodes, create network partitions, heal partitions, adjust simulation speed — all from the browser
- **Event Timeline** — Scrolling log of every protocol event with color-coded entries and filtering
- **Live Metrics Dashboard** — Total/alive/suspect/dead counts, messages per second, connection status
- **Virtual Network Layer** — Configurable latency, jitter, and packet loss without real networking overhead
- **Network Partition Simulation** — Split the cluster into isolated groups and observe independent failure detection, then heal and watch reconvergence

## Quick Start

### Docker

```bash
docker build -t gossip-mesh-visualizer .
docker run -p 8080:8080 gossip-mesh-visualizer
```

### From Source

```bash
git clone https://github.com/rayancheca/gossip-mesh-visualizer.git
cd gossip-mesh-visualizer
go run main.go --port 8080 --nodes 8
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

### Configuration

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | `8080` | HTTP server port |
| `--nodes` | `5` | Initial cluster size |
| `--latency` | `10ms` | Base virtual network latency |
| `--jitter` | `5ms` | Latency jitter range |

## Usage

1. **Start** — The cluster initializes with N nodes that immediately begin the SWIM protocol
2. **Observe** — Watch message particles flow between nodes as they ping each other
3. **Add Nodes** — Click "Add Node" or "Add N Nodes" to grow the cluster
4. **Kill Nodes** — Click "Kill" next to any node to simulate a crash (no graceful leave)
5. **Partition** — Select nodes into Group A and Group B, then "Create Partition" to isolate them
6. **Heal** — Click "Heal Partition" to restore connectivity and watch reconvergence
7. **Speed** — Use the slider to speed up or slow down the simulation

### What the Colors Mean

| Color | State | Meaning |
|-------|-------|---------|
| 🟢 Green | Alive | Node is healthy and responding to pings |
| 🟡 Amber | Suspect | Node failed to respond; suspicion timer running |
| 🔴 Red | Dead | Suspicion timer expired; node declared dead |
| ⚫ Gray | Left | Node gracefully left the cluster |

## Architecture

```
Browser (D3.js)                     Go Backend
┌──────────────────┐        ┌──────────────────────┐
│ Force Graph      │◄──WS──►│ WebSocket Manager    │
│ Timeline         │        │        ▲              │
│ Controls         │        │   Event Bus           │
│ Metrics          │        │    ▲  ▲  ▲            │
└──────────────────┘        │ Node Node Node        │
                            │  (SWIM goroutines)    │
                            │        ▼              │
                            │  Virtual Network      │
                            │  (channels + latency) │
                            └──────────────────────┘
```

## SWIM Protocol Deep Dive

This project implements the SWIM protocol as described in the [SWIM paper](https://www.cs.cornell.edu/projects/Quicksilver/public_pdfs/SWIM.pdf) (Das et al., 2002):

### Protocol Round

Every protocol period (default 500ms), each node:
1. Selects a random alive/suspect member
2. Sends a **Ping** and waits for an **Ack**
3. If no Ack within timeout, sends **Ping-Req** to K random other members (indirect ping)
4. Each delegate pings the target on the requester's behalf and relays any Ack
5. If still no Ack, the target is marked **Suspect**

### Suspicion Sub-Protocol

- Suspect nodes have a suspicion timer (default 1500ms)
- If the timer expires without an Alive refutation, the node is declared **Dead**
- A suspected node can refute by incrementing its incarnation number and broadcasting an Alive message
- Higher incarnation numbers override suspicion — this prevents false positives from transient network issues

### Gossip Piggybacking

State updates are piggybacked on Ping/Ack messages rather than sent as separate gossip rounds. Each message carries the sender's view of the cluster, enabling O(1) protocol overhead per period regardless of cluster size.

## Project Structure

```
├── main.go                 # Entry point: flags, wiring, graceful shutdown
├── pkg/
│   ├── swim/
│   │   ├── node.go         # SWIM node: state machine, ping/ack, suspicion
│   │   ├── cluster.go      # Cluster manager: add/remove/kill nodes
│   │   ├── message.go      # Protocol message types
│   │   └── state.go        # Node state enum
│   ├── network/
│   │   ├── virtual.go      # Virtual network with latency/jitter/loss
│   │   └── partition.go    # Network partition logic
│   ├── events/
│   │   ├── bus.go          # Pub-sub event bus with history
│   │   └── types.go        # Event type definitions
│   └── server/
│       ├── handler.go      # HTTP route registration
│       ├── websocket.go    # WebSocket connection manager
│       └── api.go          # Command handler (add/kill/partition/etc.)
└── web/
    ├── index.html          # Single-page layout
    ├── css/style.css       # Dark theme, grid layout
    └── js/
        ├── app.js          # Main app: WebSocket, event routing
        ├── graph.js        # D3.js force-directed graph
        ├── timeline.js     # Event timeline panel
        ├── controls.js     # Control panel
        └── metrics.js      # Live metrics dashboard
```

## Contributing

Contributions are welcome! Please open an issue first to discuss what you'd like to change.

## License

[MIT](LICENSE)
