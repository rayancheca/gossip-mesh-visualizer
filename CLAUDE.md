# Agent Instructions — Read Before Every Action

- Read state.md FIRST before touching any code
- Never skip a step in the implementation plan — do them in order
- After every working feature: git add -A && git commit -m "feat: description"
- Update state.md after completing each numbered implementation step
- Always run the code and verify it works before marking a step done
- If something fails, fix it before moving on — do not leave broken code
- Write README.md progressively as you build — not all at once at the end
- Prioritize correctness first, then functionality, then visual polish
- The project must look good — use rich formatting, colors, proper UI

---

# Gossip Mesh Visualizer — Full Technical Specification

## 3a. Project Identity

- **Full project name:** Gossip Mesh Visualizer
- **Repo name:** gossip-mesh-visualizer
- **Tagline:** A real-time visualization engine for gossip protocol convergence across simulated distributed clusters
- **Problem statement:** Gossip protocols (SWIM, Serf, Memberlist) are foundational to distributed systems but notoriously difficult to reason about. Engineers building or debugging cluster membership systems have no way to *see* how protocol state propagates — they're stuck reading logs and guessing at convergence timing. Gossip Mesh Visualizer runs a full SWIM protocol simulation in Go and streams every state change to a browser-based D3.js force-directed graph in real time, letting engineers visually observe join cascades, failure detection, suspicion sub-protocols, and convergence patterns.
- **Target user:** Distributed systems engineers, SREs debugging cluster membership, students learning gossip protocols, anyone building on Hashicorp Memberlist/Serf.

## 3b. Architecture Overview

### System Architecture

```
┌─────────────────────────────────────────────────────┐
│                   Browser (D3.js)                    │
│  ┌───────────┐  ┌──────────┐  ┌──────────────────┐  │
│  │ Force      │  │ Timeline │  │ Control Panel    │  │
│  │ Graph      │  │ Panel    │  │ (add/kill/partition)│
│  └─────▲─────┘  └────▲─────┘  └────────┬─────────┘  │
│        │              │                 │            │
│        └──────────────┴─────────────────┘            │
│                       │ WebSocket                    │
└───────────────────────┼──────────────────────────────┘
                        │
┌───────────────────────┼──────────────────────────────┐
│              Go HTTP/WS Server                       │
│  ┌────────────────────▼─────────────────────────┐    │
│  │           Event Bus (channels)               │    │
│  └────▲───────────▲──────────▲──────────────────┘    │
│       │           │          │                       │
│  ┌────┴───┐  ┌────┴───┐  ┌──┴─────┐                │
│  │ Node 1 │  │ Node 2 │  │ Node N │  Sim Cluster   │
│  │ (SWIM) │◄►│ (SWIM) │◄►│ (SWIM) │                │
│  └────────┘  └────────┘  └────────┘                │
│       ▲           ▲          ▲                       │
│       │           │          │                       │
│  ┌────┴───────────┴──────────┴──────────────────┐    │
│  │        Virtual Network Layer                  │    │
│  │  (latency simulation, partition support)      │    │
│  └──────────────────────────────────────────────┘    │
└──────────────────────────────────────────────────────┘
```

### Data Flow

1. User opens browser → establishes WebSocket connection to Go server
2. User clicks "Start Cluster" → Go server spawns N goroutine-based SWIM nodes
3. Each node runs the SWIM protocol: periodic pings, indirect pings, suspicion, failure detection
4. Every state change (node join, suspect, fail, alive, leave) is published to an event bus
5. Event bus fans out events to all connected WebSocket clients as JSON
6. D3.js receives events and updates force-directed graph: node colors change, edges animate, metrics update
7. User can inject chaos: kill nodes, create network partitions, add new nodes — all via control panel
8. Timeline panel shows a scrolling log of all protocol events with timestamps

### Key Design Decisions

1. **In-process simulation (not real networking):** Nodes communicate via Go channels through a virtual network layer. This allows precise control over latency, packet loss, and partitions without needing Docker networking. The virtual network layer makes chaos injection trivial.
2. **SWIM protocol (not basic gossip):** SWIM (Scalable Weakly-consistent Infection-style Process Group Membership) is what Hashicorp's Memberlist uses. It has interesting sub-protocols (suspicion, indirect ping) that create visually rich behavior.
3. **Server-sent events via WebSocket (not polling):** Sub-millisecond event delivery to the browser. Each event is a discrete JSON message with type, source node, target node, and metadata.
4. **D3.js force simulation (not a charting library):** Force-directed graphs naturally show cluster topology and make state propagation visually intuitive. Nodes repel, edges show communication, colors show state.

### What Makes This Architecture Non-Trivial

- Concurrent SWIM protocol implementation with proper state machines per node
- Virtual network layer with configurable latency, jitter, and partition support
- Lock-free event bus connecting N goroutines to M WebSocket clients
- Real-time force graph that smoothly handles dynamic node addition/removal
- Chaos engineering controls that modify the simulation topology at runtime

## 3c. Complete Tech Stack

| Technology | What | Why This One | Alternative Considered |
|---|---|---|---|
| **Go 1.22+** | Backend language | Goroutines map perfectly to simulated nodes — each node is a goroutine. Channels are the natural virtual network. Strong concurrency primitives. | Rust (too heavy for this scope), Node.js (poor concurrency model for simulating many nodes) |
| **gorilla/websocket** | WebSocket server | De facto Go WebSocket library. Battle-tested, clean API. | nhooyr/websocket (newer but less ecosystem support) |
| **net/http (stdlib)** | HTTP server | Go's stdlib HTTP server is production-grade. No framework needed for serving static files + one WS endpoint. | Gin/Echo (unnecessary complexity) |
| **D3.js v7** | Force-directed graph | The gold standard for data-driven DOM manipulation. Force simulation API is exactly what we need. | Cytoscape.js (heavier, less control), Three.js (3D overkill) |
| **Vanilla JS (ES modules)** | Frontend logic | No build step needed. WebSocket API is native. D3 handles all rendering. A framework would add complexity with zero benefit. | React (unnecessary for a single-page visualization) |
| **CSS custom properties + modern CSS** | Styling | Dark theme with CSS variables for the node state colors. Grid layout for panels. | Tailwind (needs build step), SCSS (unnecessary) |
| **Docker + Docker Compose** | Containerization | Single command to run. Ensures reproducibility. | Makefile-only (less portable) |

## 3d. Full Feature List

### Core Features (MVP)

1. **SWIM Protocol Engine** — Full implementation of SWIM protocol: periodic ping, ping-req (indirect ping), suspicion sub-protocol with configurable timeouts, state transitions (alive → suspect → dead)
2. **Virtual Network Layer** — In-process message passing between nodes with configurable base latency, jitter, and packet loss rate
3. **Node Lifecycle Management** — Add nodes to running cluster, gracefully leave, hard-kill nodes, observe protocol-driven failure detection
4. **Event Bus** — Publish-subscribe system connecting simulation goroutines to WebSocket clients, with event types: node_join, node_leave, node_suspect, node_dead, node_alive, ping, ping_req, ack
5. **WebSocket Streaming Server** — Serves the frontend, handles WebSocket upgrades, streams events as JSON, receives control commands
6. **Force-Directed Graph Visualization** — D3.js force simulation showing nodes as circles (colored by state), edges showing recent communication, smooth transitions on state changes
7. **Control Panel** — Browser UI to: start/stop simulation, add N nodes, kill specific node, create network partition between groups, adjust simulation speed
8. **Event Timeline** — Scrolling log panel showing protocol events with timestamps, color-coded by event type
9. **Cluster Metrics Dashboard** — Live counters: total nodes, alive/suspect/dead counts, messages per second, convergence time after last event
10. **Network Partition Simulation** — Split cluster into isolated groups, observe independent failure detection, then heal partition and watch reconvergence

### Stretch Features

11. **Convergence Heatmap** — Matrix showing which node knows about which other node's state, revealing information propagation patterns
12. **Latency Controls** — Slider to adjust virtual network latency in real-time, observe how higher latency affects convergence
13. **Export/Replay** — Save event stream to JSON, replay past simulations
14. **Comparison Mode** — Run two clusters side-by-side with different parameters to compare convergence behavior

## 3e. Complete File and Folder Structure

```
gossip-mesh-visualizer/
├── CLAUDE.md                    # Agent instructions and full project specification
├── state.md                     # Current build state and progress tracking
├── README.md                    # Project documentation with architecture and usage
├── Dockerfile                   # Multi-stage build: Go binary + static assets
├── docker-compose.yml           # Single-command startup
├── go.mod                       # Go module definition
├── go.sum                       # Go dependency checksums
├── main.go                      # Entry point: parse flags, start server and simulation
├── cmd/
│   └── server.go                # HTTP server setup, route registration, graceful shutdown
├── pkg/
│   ├── swim/
│   │   ├── node.go              # SWIM node: state machine, ping/ack logic, suspicion timers
│   │   ├── cluster.go           # Cluster manager: add/remove nodes, coordinate protocol rounds
│   │   ├── message.go           # Protocol message types: Ping, PingReq, Ack, Suspect, Dead, Alive
│   │   └── state.go             # Node state enum (Alive, Suspect, Dead, Left) and transitions
│   ├── network/
│   │   ├── virtual.go           # Virtual network: message routing with latency/jitter/loss simulation
│   │   └── partition.go         # Network partition logic: partition groups, heal, check reachability
│   ├── events/
│   │   ├── bus.go               # Event bus: publish from simulation goroutines, subscribe for WS clients
│   │   └── types.go             # Event type definitions and JSON serialization
│   └── server/
│       ├── handler.go           # HTTP handlers: static files, WebSocket upgrade
│       ├── websocket.go         # WebSocket connection manager: read commands, write events
│       └── api.go               # REST-like command handlers: add node, kill node, partition, config
├── web/
│   ├── index.html               # Single page: graph canvas, timeline, control panel, metrics bar
│   ├── css/
│   │   └── style.css            # Dark theme, grid layout, node state colors, animations
│   ├── js/
│   │   ├── app.js               # Main entry: WebSocket connection, event routing to components
│   │   ├── graph.js             # D3.js force-directed graph: nodes, links, state color transitions
│   │   ├── timeline.js          # Scrolling event timeline with color-coded entries
│   │   ├── controls.js          # Control panel: buttons, sliders, partition group selector
│   │   └── metrics.js           # Live metrics counters and convergence timer
│   └── lib/
│       └── d3.v7.min.js         # D3.js v7 library (vendored, no CDN dependency)
└── scripts/
    └── demo.sh                  # Script to run a preset demo scenario (start, add nodes, kill, partition)
```

## 3f. Implementation Steps in Strict Order

### Step 1: Project scaffolding and Go module setup
- Create all directories in the file structure
- Initialize Go module: `go mod init github.com/rayancheca/gossip-mesh-visualizer`
- Create a minimal main.go that prints "Gossip Mesh Visualizer" and exits
- **Verify:** `go run main.go` prints the message
- **Commit:** `feat: project scaffolding and Go module initialization`

### Step 2: Define protocol message types and node states
- Create `pkg/swim/state.go`: Define NodeState enum (Alive, Suspect, Dead, Left) with String() method
- Create `pkg/swim/message.go`: Define message types (Ping, PingReq, Ack, Suspect, Alive, Dead, Compound) as typed constants. Define Message struct with fields: Type, SeqNo, SourceID, TargetID, Payload (gossip updates list), Timestamp
- Create `pkg/events/types.go`: Define Event struct (Type string, SourceID string, TargetID string, Data map[string]interface{}, Timestamp int64) with JSON tags. Define event type constants (EventNodeJoin, EventNodeLeave, etc.)
- **Verify:** Write a test in swim package that creates messages and states, confirm they serialize to JSON correctly
- **Commit:** `feat: define SWIM protocol messages and node state types`

### Step 3: Build the virtual network layer
- Create `pkg/network/virtual.go`: VirtualNetwork struct with fields: nodes map[string]chan Message, latency time.Duration, jitter time.Duration, lossRate float64, mu sync.RWMutex
- Methods: Register(nodeID) returns receive channel, Send(from, to, msg) — applies latency+jitter via goroutine sleep then delivers to target channel (with loss probability), Deregister(nodeID), SetLatency(), SetJitter(), SetLossRate()
- **Verify:** Write a test that registers two nodes, sends messages, confirms delivery with approximate latency. Test packet loss with lossRate=1.0 confirming no delivery.
- **Commit:** `feat: virtual network layer with latency and packet loss simulation`

### Step 4: Build network partition support
- Create `pkg/network/partition.go`: Extend VirtualNetwork with partitions field (map of partition group sets). Methods: CreatePartition(groupA []string, groupB []string) — messages between groups are dropped, HealPartition() — remove all partition rules, CanReach(from, to string) bool
- Modify Send() to check CanReach before delivering
- **Verify:** Test that nodes in different partition groups cannot communicate, nodes in same group can
- **Commit:** `feat: network partition simulation support`

### Step 5: Implement SWIM node core — ping/ack cycle
- Create `pkg/swim/node.go`: Node struct with fields: ID string, State NodeState, network *VirtualNetwork, members map[string]NodeState, membersMu sync.RWMutex, seqNo uint64, incarnation uint64, eventCh chan Event, stopCh chan struct{}
- Constructor: NewNode(id, network, eventCh)
- Method: Start() — launches goroutine running protocol loop
- Protocol loop: every tick (configurable, default 500ms), select a random member, send Ping, wait for Ack with timeout. If no Ack, initiate indirect ping via K random other members (ping-req). If still no Ack, mark as Suspect.
- Method: handleMessage() — process incoming Ping (reply with Ack), PingReq (forward ping and relay ack), Ack (cancel pending timeout)
- Method: Stop() — signals stop channel
- **Verify:** Create 3 nodes on a virtual network, start them, confirm they exchange pings/acks (log output)
- **Commit:** `feat: SWIM node core with ping/ack protocol cycle`

### Step 6: Implement suspicion sub-protocol and failure detection
- Add to node.go: suspicion timer management. When a node is marked Suspect, start a suspicion timer (configurable, default 3 protocol periods). If timer expires without receiving an Alive message, mark node as Dead.
- Implement state transitions: Alive → Suspect (failed ping-req) → Dead (suspicion timeout). Allow Suspect → Alive if the suspected node successfully replies.
- Add incarnation number logic: when a node hears it's been suspected, it increments its incarnation number and broadcasts Alive with the new incarnation. Higher incarnation numbers override suspicion.
- Emit events on every state transition: publish to eventCh
- **Verify:** Create 5 nodes, kill one (stop its goroutine), observe that the dead node is detected as Suspect then Dead within expected timeframes
- **Commit:** `feat: suspicion sub-protocol with incarnation numbers and failure detection`

### Step 7: Build the cluster manager
- Create `pkg/swim/cluster.go`: Cluster struct managing a collection of nodes. Fields: nodes map[string]*Node, network *VirtualNetwork, eventBus *EventBus, mu sync.RWMutex, config ClusterConfig
- ClusterConfig: ProtocolPeriod, SuspicionTimeout, IndirectPingCount, BaseLatency, Jitter
- Methods: NewCluster(config), AddNode(id) — creates node, registers with network, broadcasts join to existing members, starts node goroutine. RemoveNode(id) — graceful leave (node broadcasts leave intent). KillNode(id) — hard stop (just stops goroutine, no leave broadcast, simulates crash). GetState() — returns snapshot of all nodes and their states.
- **Verify:** Create cluster with 5 nodes, verify all nodes discover each other. Kill one node, verify failure detection works through the cluster.
- **Commit:** `feat: cluster manager with add, remove, and kill node operations`

### Step 8: Build the event bus
- Create `pkg/events/bus.go`: EventBus struct. Fields: subscribers map[string]chan Event, mu sync.RWMutex, history []Event (ring buffer, last 1000 events)
- Methods: Subscribe(id) returns channel, Unsubscribe(id), Publish(event) — fan out to all subscribers non-blocking (use select with default to skip slow consumers), History(n) returns last n events
- **Verify:** Test with 3 subscribers, publish 10 events, verify all subscribers receive all events. Test that slow subscriber doesn't block others.
- **Commit:** `feat: event bus with fan-out and history buffer`

### Step 9: Build HTTP server with static file serving
- Create `cmd/server.go`: Server struct wrapping http.ServeMux. Setup routes: / serves web/index.html, /static/ serves web/ directory, /ws upgrades to WebSocket
- Create `pkg/server/handler.go`: RegisterRoutes function
- Update main.go: parse flags (--port, --nodes), create server, start listening
- Create minimal web/index.html with just a "Gossip Mesh Visualizer" heading
- **Verify:** `go run main.go --port 8080`, open browser to localhost:8080, see the heading
- **Commit:** `feat: HTTP server with static file serving`

### Step 10: Build WebSocket connection manager
- Create `pkg/server/websocket.go`: WSManager struct. Fields: clients map[string]*websocket.Conn, eventBus *EventBus, mu sync.RWMutex
- Method: HandleUpgrade(w, r) — upgrade connection, register as event bus subscriber, spawn read and write goroutines
- Write goroutine: read from event subscription channel, serialize to JSON, write to WebSocket
- Read goroutine: read JSON commands from client (addNode, killNode, partition, heal, setConfig), dispatch to cluster manager
- Create `pkg/server/api.go`: Command struct (Action string, Params map[string]interface{}), command dispatcher
- **Verify:** Connect via wscat or browser console, verify events stream through
- **Commit:** `feat: WebSocket connection manager with bidirectional communication`

### Step 11: Wire everything together in main.go
- Update main.go: Create VirtualNetwork → EventBus → Cluster → WSManager → Server
- On startup: create initial cluster with --nodes count (default 5)
- Add graceful shutdown on SIGINT/SIGTERM
- **Verify:** `go run main.go`, see nodes start, open browser, see WebSocket connection established
- **Commit:** `feat: wire simulation engine to WebSocket server`

### Step 12: Build the frontend layout and dark theme
- Create web/css/style.css: CSS custom properties for dark theme colors (--bg-primary: #0a0e17, --bg-secondary: #131a2b, --accent: #00d4ff, --node-alive: #00ff88, --node-suspect: #ffaa00, --node-dead: #ff4444, --node-left: #666666). CSS Grid layout: graph canvas (main area), control panel (right sidebar), timeline (bottom panel), metrics bar (top bar). Smooth transitions for all interactive elements.
- Update web/index.html: Full HTML structure with all panels, proper meta tags, dark background
- **Verify:** Open in browser, verify dark theme renders correctly, all panels are positioned
- **Commit:** `feat: frontend layout with dark theme and panel structure`

### Step 13: Build the D3.js force-directed graph
- Download D3.js v7 minified to web/lib/d3.v7.min.js
- Create web/js/graph.js: ForceGraph class
  - SVG setup with zoom/pan behavior
  - Force simulation: forceLink, forceManyBody (repulsion), forceCenter, forceCollide
  - Node rendering: circles with radius based on state, colored by state (using CSS custom property values), label with node ID
  - Link rendering: lines between nodes that recently communicated, opacity fading over time
  - Methods: addNode(id, state), removeNode(id), updateNodeState(id, newState) with smooth color transition, addCommunication(from, to, type) — briefly highlights the link
  - Smooth enter/exit transitions using D3 transitions
- **Verify:** Manually call addNode() several times in browser console, see nodes appear and arrange themselves
- **Commit:** `feat: D3.js force-directed graph with node state visualization`

### Step 14: Build the event timeline panel
- Create web/js/timeline.js: Timeline class
  - Renders into the bottom panel
  - Each event is a row: timestamp, colored dot (by event type), source → target, description
  - Auto-scrolls to bottom, max 200 visible entries (older ones removed from DOM)
  - Color coding: join=green, leave=gray, suspect=amber, dead=red, alive=green, ping=blue (dim), ack=blue (dim)
  - Method: addEvent(event) — prepends entry with smooth slide-in animation
  - Filter buttons: show/hide ping/ack events (they're high frequency)
- **Verify:** Manually add events via console, see them appear with correct styling
- **Commit:** `feat: event timeline panel with color-coded protocol events`

### Step 15: Build the control panel
- Create web/js/controls.js: ControlPanel class
  - "Start Cluster" / "Stop Cluster" toggle button
  - "Add Node" button (adds one node to the running cluster)
  - "Add N Nodes" with input field
  - Node list with "Kill" button next to each node
  - Partition controls: two multi-select lists for Group A and Group B, "Create Partition" and "Heal" buttons
  - Simulation speed slider (0.5x to 5x)
  - Each control sends a JSON command over WebSocket
  - Visual feedback: buttons disable briefly after click, partition groups highlighted on graph
- **Verify:** Click buttons, verify WebSocket messages are sent (check network tab)
- **Commit:** `feat: control panel with cluster management and partition controls`

### Step 16: Build the metrics dashboard
- Create web/js/metrics.js: MetricsDashboard class
  - Top bar showing: Total Nodes, Alive, Suspect, Dead, Messages/sec, Time Since Last Event
  - Each metric is a card with label, large number, and subtle color
  - Messages/sec calculated as rolling 5-second window
  - Updates reactively as events arrive
  - Convergence indicator: after a disruption (kill/partition), shows time until all nodes agree on cluster state
- **Verify:** Start simulation, see metrics update in real time
- **Commit:** `feat: live metrics dashboard with convergence tracking`

### Step 17: Build the main frontend app and wire WebSocket to components
- Create web/js/app.js: Main application class
  - Establishes WebSocket connection with auto-reconnect
  - Routes incoming events to graph, timeline, and metrics components
  - Sends control commands from control panel over WebSocket
  - Connection status indicator (green dot = connected, red = disconnected)
  - Initial state sync: on connect, server sends full cluster state snapshot
- Update index.html to load all JS modules
- **Verify:** Full integration test: start server, open browser, see nodes appear on graph, events in timeline, metrics updating
- **Commit:** `feat: wire frontend components to WebSocket event stream`

### Step 18: Add communication link animations
- Update graph.js: When a ping/ack/ping-req event arrives, draw an animated particle traveling along the link from source to target. Different colors for different message types (ping=cyan, ack=green, ping-req=amber). Particles fade out after reaching destination. This makes the gossip protocol visually alive.
- **Verify:** Watch the graph — see particles flowing between nodes during normal operation
- **Commit:** `feat: animated message particles on graph edges`

### Step 19: Polish and visual refinements
- Add subtle glow effect on active nodes (CSS box-shadow or SVG filter)
- Add pulse animation when node state changes
- Smooth graph re-layout when nodes are added/removed
- Add tooltip on node hover showing: ID, state, incarnation number, known members count
- Add partition visualization: dashed line or shaded regions separating partitioned groups
- Ensure responsive layout works at various window sizes
- **Verify:** Full visual review — the interface should look polished and professional
- **Commit:** `feat: visual polish — glow effects, tooltips, partition visualization`

### Step 20: Write comprehensive README.md
- Write full README with: project logo/banner description, badges (Go version, license), one-paragraph problem statement, animated GIF description placeholder, installation (go install, Docker, from source), usage examples with expected output, architecture diagram (text-based), technical deep-dive on SWIM protocol implementation, configuration options table, contributing guidelines, MIT license
- **Verify:** README renders correctly on GitHub (check markdown)
- **Commit:** `feat: comprehensive README with architecture docs`

### Step 21: Docker setup
- Create Dockerfile: multi-stage build — stage 1 builds Go binary, stage 2 copies binary + web/ assets into minimal alpine image
- Create docker-compose.yml: single service, port mapping, optional environment variables for config
- Create scripts/demo.sh: starts the server, waits, then sends a sequence of curl commands to add nodes, kill one, create partition, heal — scripted demo
- **Verify:** `docker build -t gossip-mesh-visualizer .` and `docker run -p 8080:8080 gossip-mesh-visualizer` — full app works in container
- **Commit:** `feat: Docker setup and demo script`

### Step 22: Final testing and edge cases
- Test with 20+ nodes — verify performance is acceptable
- Test rapid add/remove cycles
- Test partition + heal + partition sequences
- Test WebSocket reconnection
- Test browser refresh (should get current state snapshot)
- Fix any bugs found
- **Commit:** `fix: edge cases and stability improvements`

## 3g. README Specification

### Badges
- Go version (1.22+)
- License (MIT)
- Docker pulls (if applicable)

### Sections
1. **Header** — Project name + tagline + screenshot/GIF description
2. **The Problem** — Why gossip protocols are hard to understand without visualization
3. **Features** — Bullet list with brief descriptions
4. **Quick Start** — Docker one-liner, then from-source instructions
5. **Usage** — How to interact with the control panel, what the colors mean
6. **Architecture** — Text diagram of system components, explanation of data flow
7. **SWIM Protocol Deep Dive** — How SWIM works, what this implementation covers, references to the paper
8. **Configuration** — Table of flags/env vars and their defaults
9. **Contributing** — Standard open-source contributing guidelines
10. **License** — MIT

### Demo GIF Description
The GIF should show: starting a cluster with 10 nodes → nodes arranging themselves in the force graph → message particles flowing → killing 2 nodes → suspicion turning amber → failure detection turning red → adding new nodes → creating a partition → two isolated groups → healing → reconvergence cascade.

## 3h. Visual and UX Requirements

### Color Scheme (Dark Theme)
- Background: Deep navy (#0a0e17)
- Panel backgrounds: Slightly lighter navy (#131a2b) with subtle border (#1e2d4a)
- Primary accent: Electric cyan (#00d4ff) — used for links, active elements
- Node Alive: Bright green (#00ff88)
- Node Suspect: Amber (#ffaa00)  
- Node Dead: Red (#ff4444)
- Node Left: Gray (#666666)
- Text: Light gray (#e0e6f0)
- Subtle text: Muted gray (#6b7a99)

### Graph Appearance
- Nodes are circles with 12px radius, 2px stroke
- Active nodes have a soft glow (matching their state color, 50% opacity, 8px blur)
- Communication links are thin lines (1px) that briefly brighten when a message passes
- Message particles are small dots (4px) that travel along links with a trailing fade
- Node labels are small text below each circle, semi-transparent until hover
- Zoom and pan via mouse wheel and drag on background

### Control Panel
- Right sidebar, 280px wide
- Section headers with subtle dividers
- Buttons styled with border, no fill, accent color border — fill on hover
- Kill buttons are red-bordered
- Partition group selectors use a split-list design
- Sliders use custom styled range inputs matching the theme

### Timeline
- Bottom panel, 200px tall, scrollable
- Monospace font for entries
- Each entry: [HH:MM:SS.mmm] [colored dot] Source → Target: Description
- Ping/Ack events shown dimmer than state-change events
- Filter toggles in the panel header

### Metrics Bar
- Top bar, 48px tall, flex row
- Each metric in a "card" with label (small, muted) and value (large, accent colored)
- Dead count shown in red, Suspect in amber
- Messages/sec with subtle sparkline or just the number
