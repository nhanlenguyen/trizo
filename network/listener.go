package network

import (
	"fmt"
	"net"
)

// Listener holds the UDP connection.
type Listener struct {
	conn *net.UDPConn
}

// NewListener creates a UDP listener on the given port (e.g. ":5353").
// Note: port 53 requires root. Use ":5353" for local testing.
func NewListener(addr string) (*Listener, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return nil, err
	}

	fmt.Println("DNS server listening on", addr)
	return &Listener{conn: conn}, nil
}

// Serve starts the main loop: receive a packet, handle it, send a response.
// handler is a function you provide that takes a query and returns answers.
func (l *Listener) Serve(handler func(DNSMessage) []DNSRecord) {
	buf := make([]byte, 512) // DNS messages are max 512 bytes over UDP

	for {
		n, clientAddr, err := l.conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}

		// Parse the raw bytes into a structured message
		query := Parse(buf[:n])

		// Ask the handler what to answer
		answers := handler(query)

		// Build the response and send it back to the client
		response := BuildResponse(query, answers)
		l.conn.WriteToUDP(response, clientAddr)
	}
}

// Close shuts down the listener.
func (l *Listener) Close() {
	l.conn.Close()
}
