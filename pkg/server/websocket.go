package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gorilla/websocket"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/events"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/swim"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type WSManager struct {
	eventBus *events.EventBus
	handler  *CommandHandler
	cluster  *swim.Cluster
	clients  map[string]*websocket.Conn
	mu       sync.RWMutex
	nextID   atomic.Uint64
}

func NewWSManager(eventBus *events.EventBus, handler *CommandHandler, cluster *swim.Cluster) *WSManager {
	return &WSManager{
		eventBus: eventBus,
		handler:  handler,
		cluster:  cluster,
		clients:  make(map[string]*websocket.Conn),
	}
}

func (wm *WSManager) HandleUpgrade(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	clientID := fmt.Sprintf("ws-%d", wm.nextID.Add(1))
	wm.mu.Lock()
	wm.clients[clientID] = conn
	wm.mu.Unlock()

	log.Printf("Client connected: %s", clientID)

	wm.sendInitialState(conn)

	subCh := wm.eventBus.Subscribe(clientID)
	go wm.writeLoop(clientID, conn, subCh)
	go wm.readLoop(clientID, conn)
}

func (wm *WSManager) sendInitialState(conn *websocket.Conn) {
	state := wm.cluster.GetState()
	msg := map[string]any{
		"type":  "state_sync",
		"nodes": state,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	conn.WriteMessage(websocket.TextMessage, data)
}

func (wm *WSManager) writeLoop(clientID string, conn *websocket.Conn, eventCh chan events.Event) {
	defer func() {
		wm.cleanup(clientID)
	}()

	for event := range eventCh {
		data, err := json.Marshal(event)
		if err != nil {
			continue
		}
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			return
		}
	}
}

func (wm *WSManager) readLoop(clientID string, conn *websocket.Conn) {
	defer func() {
		wm.cleanup(clientID)
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}

		resp, err := wm.handler.Handle(data)
		if err != nil {
			continue
		}
		conn.WriteMessage(websocket.TextMessage, resp)
	}
}

func (wm *WSManager) cleanup(clientID string) {
	wm.mu.Lock()
	if conn, ok := wm.clients[clientID]; ok {
		conn.Close()
		delete(wm.clients, clientID)
	}
	wm.mu.Unlock()
	wm.eventBus.Unsubscribe(clientID)
	log.Printf("Client disconnected: %s", clientID)
}
