package config

// Config holds all settings for the DNS server.
type Config struct {
	Port     string // e.g. ":5353" (use ":53" in production, needs root)
	Upstream string // upstream DNS to forward unknown queries, e.g. "8.8.8.8:53"
	TTL      uint32 // default TTL in seconds for local zone records
}

// Default returns a Config with sensible defaults for local development.
func Default() Config {
	return Config{
		Port:     ":5354",
		Upstream: "8.8.8.8:53",
		TTL:      300,
	}
}
