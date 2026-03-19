# Trizo — Lightweight DNS Server

A simple DNS server written in Go from scratch
It covers the core concepts behind how DNS works: wire format parsing, trie-based lookups, LRU caching, and upstream forwarding.

---

## Features

- UDP DNS server (RFC 1035)
- Parses and encodes DNS wire format manually (no libraries)
- Local zone records (like `/etc/hosts` but served over DNS)
- Trie data structure for fast domain lookups
- LRU cache with TTL expiry for upstream responses
- Upstream forwarding to any public DNS (default: `8.8.8.8`)
- Graceful shutdown on `Ctrl+C`

---

## Project Structure

```
trizo/
├── main.go               # Entry point — wires everything together
├── go.mod
│
├── config/
│   └── config.go         # Server settings (port, upstream, TTL)
│
├── network/
│   ├── packet.go         # DNS wire format: parse incoming, build outgoing
│   └── listener.go       # UDP server loop
│
├── resolver/
│   ├── resolver.go       # Lookup logic: cache → zone → upstream
│   └── cache.go          # LRU cache with TTL
│
└── zone/
    ├── trie.go            # Trie for fast domain name lookups
    └── zone.go            # Local zone records (A, CNAME, AAAA)
```

---

## How It Works

Every DNS query goes through three steps in order:

```
Incoming query
      │
      ▼
 1. Cache hit?   ──yes──▶ return cached answer (fastest)
      │ no
      ▼
 2. Zone hit?    ──yes──▶ return local record + store in cache
      │ no
      ▼
 3. Upstream     ────────▶ forward to 8.8.8.8 + store in cache
```

### DNS Packet Format

Every DNS message on the wire looks like this:

```
+--------+----------+--------+------------+
| Header | Question | Answer | Additional |
| 12 bytes|  name+type | RRs  |    RRs    |
+--------+----------+--------+------------+
```

The header contains a 16-bit flags field that tells us if it is a query (`QR=0`) or a response (`QR=1`), and the result code (`RCODE`).

Domain names are encoded as length-prefixed labels:

```
"www.example.com"  →  [3]www[7]example[3]com[0]
```

### Trie

Domain names are stored right-to-left (TLD first) in a trie so that the structure mirrors the DNS hierarchy:

```
root
 └── com
      └── example
           ├── www      → A 1.2.3.4
           └── api      → A 5.6.7.8
```

This makes subdomain and wildcard lookups natural to implement.

### LRU Cache

The cache uses a **hashmap + doubly linked list**:

- Map gives `O(1)` lookup by `name + type`
- List keeps entries ordered by recency (most recent at the tail)
- When capacity is full, the entry at the head (least recently used) is evicted
- Each entry carries a TTL — expired entries are treated as misses

```
head <──> [LRU] <──> ... <──> [MRU] <──> tail
           evict here          insert here
```

---

## Getting Started

**Requirements:** Go 1.22+

```bash
git clone <repo>
cd trizo
go run main.go
```

The server starts on port `5354` by default (port 53 requires root).

---

## Testing

**Query a local zone record** (defined in `main.go`):
```bash
dig @127.0.0.1 -p 5354 example.local
```

**Query an external domain** (forwarded to 8.8.8.8):
```bash
dig @127.0.0.1 -p 5354 google.com
```

**Observe caching** — run the same query twice:
```bash
dig @127.0.0.1 -p 5354 google.com
dig @127.0.0.1 -p 5354 google.com
```

Server logs will show:
```
query: google.com (type 1)
[upstream] google.com        ← first time: forwarded

query: google.com (type 1)
[cache hit] google.com       ← second time: served from cache
```

**Graceful shutdown:**
```
Ctrl+C

shutting down, received: interrupt
server stopped
```

---

## Adding Local Records

Edit `main.go` and add entries to the zone:

```go
z.Add(zone.Record{
    Name: "myapp.local",
    Type: zone.TypeA,
    TTL:  300,
    Data: net.ParseIP("192.168.1.50").To4(),
})
```

Then query it:
```bash
dig @127.0.0.1 -p 5354 myapp.local
```

---

## Configuration

Edit `config/config.go`:

| Field      | Default     | Description                        |
|------------|-------------|------------------------------------|
| `Port`     | `:5354`     | UDP port to listen on              |
| `Upstream` | `8.8.8.8:53`| Upstream DNS for unknown domains   |
| `TTL`      | `300`       | Default TTL (seconds) for records  |

---

## Concepts Covered

| Concept | File |
|---|---|
| DNS wire format (RFC 1035) | `network/packet.go` |
| UDP socket programming | `network/listener.go` |
| Trie data structure | `zone/trie.go` |
| LRU cache with TTL | `resolver/cache.go` |
| Upstream DNS forwarding | `resolver/resolver.go` |
| Graceful shutdown (signals) | `main.go` |
