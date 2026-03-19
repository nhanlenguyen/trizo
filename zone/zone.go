package zone

// Record types (matches DNS spec)
const (
	TypeA     = 1  // IPv4 address
	TypeCNAME = 5  // alias to another name
	TypeAAAA  = 28 // IPv6 address
)

// Record is one DNS answer entry stored in the zone.
type Record struct {
	Name  string
	Type  uint16
	TTL   uint32
	Data  []byte // for A: 4-byte IPv4, for CNAME: encoded domain name
}

// Zone holds all local DNS records in a trie for fast lookup.
type Zone struct {
	trie *Trie
}

func NewZone() *Zone {
	return &Zone{trie: NewTrie()}
}

// Add inserts a record into the zone.
func (z *Zone) Add(r Record) {
	existing := z.trie.Search(r.Name)
	existing = append(existing, r)
	z.trie.Insert(r.Name, existing)
}

// Lookup returns all records for a domain name, filtered by type.
// If no records match the type, returns nil.
func (z *Zone) Lookup(name string, rrtype uint16) []Record {
	all := z.trie.Search(name)
	var matched []Record
	for _, r := range all {
		if r.Type == rrtype {
			matched = append(matched, r)
		}
	}
	return matched
}
