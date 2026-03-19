package resolver

import (
	"fmt"
	"net"
	"time"

	"trizo/network"
	"trizo/zone"
)

// Resolver handles DNS lookups in three steps:
//  1. Check the LRU cache
//  2. Check the local zone (trie lookup)
//  3. Forward to upstream DNS (e.g. 8.8.8.8) if both miss
type Resolver struct {
	cache    *LRUCache
	zone     *zone.Zone
	upstream string // e.g. "8.8.8.8:53"
}

func NewResolver(z *zone.Zone, upstream string) *Resolver {
	return &Resolver{
		cache:    NewLRUCache(256),
		zone:     z,
		upstream: upstream,
	}
}

// Resolve takes a DNS question and returns answer records.
func (r *Resolver) Resolve(q network.DNSQuestion) []network.DNSRecord {
	name := q.Name
	qtype := q.Type

	// Step 1: cache hit?
	if cached := r.cache.Get(name, qtype); cached != nil {
		fmt.Println("[cache hit]", name)
		return rawToRecords(name, qtype, cached)
	}

	// Step 2: local zone hit?
	if records := r.zone.Lookup(name, qtype); len(records) > 0 {
		fmt.Println("[zone hit]", name)
		answers := zoneToRecords(records)
		r.cache.Set(name, qtype, recordsToRaw(answers), time.Duration(records[0].TTL)*time.Second)
		return answers
	}

	// Step 3: forward to upstream
	fmt.Println("[upstream]", name)
	answers, err := r.forward(q)
	if err != nil {
		fmt.Println("upstream error:", err)
		return nil
	}

	// Cache the upstream response using the TTL from the first answer
	if len(answers) > 0 {
		ttl := time.Duration(answers[0].TTL) * time.Second
		r.cache.Set(name, qtype, recordsToRaw(answers), ttl)
	}

	return answers
}

// forward sends the query to upstream DNS and returns the answer records.
func (r *Resolver) forward(q network.DNSQuestion) ([]network.DNSRecord, error) {
	raw := network.BuildQuery(1, q)

	// Send over UDP to upstream
	conn, err := net.Dial("udp", r.upstream)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(3 * time.Second))
	conn.Write(raw)

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}

	response := network.Parse(buf[:n])
	return response.Answers, nil
}

// --- Conversion helpers -----------------------------------------------------

func zoneToRecords(zrs []zone.Record) []network.DNSRecord {
	var out []network.DNSRecord
	for _, zr := range zrs {
		out = append(out, network.DNSRecord{
			Name:  zr.Name,
			Type:  zr.Type,
			Class: 1,
			TTL:   zr.TTL,
			Data:  zr.Data,
		})
	}
	return out
}

func recordsToRaw(records []network.DNSRecord) [][]byte {
	var out [][]byte
	for _, r := range records {
		out = append(out, r.Data)
	}
	return out
}

func rawToRecords(name string, qtype uint16, raw [][]byte) []network.DNSRecord {
	var out []network.DNSRecord
	for _, data := range raw {
		out = append(out, network.DNSRecord{
			Name:  name,
			Type:  qtype,
			Class: 1,
			TTL:   60,
			Data:  data,
		})
	}
	return out
}
