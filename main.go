package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/rayancheca/gossip-mesh-visualizer/pkg/events"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/network"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/server"
	"github.com/rayancheca/gossip-mesh-visualizer/pkg/swim"
)

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	nodes := flag.Int("nodes", 5, "Initial number of cluster nodes")
	latency := flag.Duration("latency", 10*time.Millisecond, "Base network latency")
	jitter := flag.Duration("jitter", 5*time.Millisecond, "Network latency jitter")
	flag.Parse()

	eventCh := make(chan events.Event, 1024)
	eventBus := events.NewEventBus()

	go func() {
		for evt := range eventCh {
			eventBus.Publish(evt)
		}
	}()

	vnet := network.NewVirtualNetwork(*latency, *jitter, 0)

	clusterConfig := swim.DefaultClusterConfig()
	clusterConfig.BaseLatency = *latency
	clusterConfig.Jitter = *jitter
	cluster := swim.NewCluster(vnet, eventCh, clusterConfig)

	cmdHandler := server.NewCommandHandler(cluster, vnet, eventBus)
	wsManager := server.NewWSManager(eventBus, cmdHandler, cluster)

	exe, _ := os.Executable()
	webDir := filepath.Join(filepath.Dir(exe), "web")
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		webDir = "web"
	}

	mux := http.NewServeMux()
	server.RegisterRoutes(mux, wsManager, webDir)

	for i := 0; i < *nodes; i++ {
		cluster.AddNode("")
	}

	addr := fmt.Sprintf(":%d", *port)
	srv := &http.Server{Addr: addr, Handler: mux}

	go func() {
		log.Printf("Gossip Mesh Visualizer running at http://localhost%s", addr)
		log.Printf("Cluster started with %d nodes", *nodes)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down...")
	cluster.StopAll()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}
