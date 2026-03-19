package zone

import "strings"

// TrieNode is one node in the trie.
// Each node represents one DNS label (e.g. "com", "example", "api").
type TrieNode struct {
	children map[string]*TrieNode
	records  []Record // records stored at this exact domain name
}

// Trie is the root of the domain name trie.
//
// We index names from right to left (TLD first) so that:
//   - "example.com"     → com → example
//   - "api.example.com" → com → example → api
//
// This makes wildcard and subdomain lookups natural.
type Trie struct {
	root *TrieNode
}

func NewTrie() *Trie {
	return &Trie{root: &TrieNode{children: make(map[string]*TrieNode)}}
}

// Insert adds records for a domain name into the trie.
func (t *Trie) Insert(name string, records []Record) {
	labels := splitReverse(name) // ["com", "example", "api"]
	node := t.root

	for _, label := range labels {
		if node.children == nil {
			node.children = make(map[string]*TrieNode)
		}
		if node.children[label] == nil {
			node.children[label] = &TrieNode{children: make(map[string]*TrieNode)}
		}
		node = node.children[label]
	}

	node.records = records
}

// Search looks up a domain name and returns its records.
// Returns nil if not found.
func (t *Trie) Search(name string) []Record {
	labels := splitReverse(name)
	node := t.root

	for _, label := range labels {
		next, ok := node.children[label]
		if !ok {
			return nil // no match
		}
		node = next
	}

	return node.records
}

// splitReverse splits "api.example.com" into ["com", "example", "api"].
// Walking TLD-first makes the trie structure mirror the DNS hierarchy.
func splitReverse(name string) []string {
	name = strings.TrimSuffix(name, ".")
	labels := strings.Split(name, ".")
	for i, j := 0, len(labels)-1; i < j; i, j = i+1, j-1 {
		labels[i], labels[j] = labels[j], labels[i]
	}
	return labels
}
