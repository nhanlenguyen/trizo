package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"trizo/config"
	"trizo/network"
	"trizo/resolver"
	"trizo/zone"
)

func main() {
	cfg := config.Default()

	// --- Set up local zone records ---
	z := zone.NewZone()

	// Add a local A record: "example.local" → 127.0.0.1
	z.Add(zone.Record{
		Name: "example.local",
		Type: zone.TypeA,
		TTL:  300,
		Data: net.ParseIP("127.0.0.1").To4(),
	})

	// Add another: "hello.local" → 192.168.1.10
	z.Add(zone.Record{
		Name: "hello.local",
		Type: zone.TypeA,
		TTL:  300,
		Data: net.ParseIP("192.168.1.10").To4(),
	})

	// --- Set up resolver (cache + zone + upstream) ---
	res := resolver.NewResolver(z, cfg.Upstream)

	// --- Start UDP listener ---
	listener, err := network.NewListener(cfg.Port)
	if err != nil {
		fmt.Println("failed to start listener:", err)
		os.Exit(1)
	}
	defer listener.Close()

	// handler is called for every incoming DNS query
	handler := func(query network.DNSMessage) []network.DNSRecord {
		if len(query.Questions) == 0 {
			return nil
		}
		q := query.Questions[0]
		fmt.Printf("query: %s (type %d)\n", q.Name, q.Type)
		return res.Resolve(q)
	}

	// Run Serve in a goroutine so main can listen for signals
	go listener.Serve(handler)

	// Block until we receive SIGINT (Ctrl+C) or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	fmt.Println("\nshutting down, received:", sig)
	listener.Close()
	fmt.Println("server stopped")
}
