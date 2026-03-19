package network

import (
	"encoding/binary"
	"strings"
)

// A DNS message has 4 parts:
//
//  +--------+
//  | Header |   always 12 bytes
//  +--------+
//  | Question|  what are we asking?
//  +--------+
//  | Answer |   the response records
//  +--------+

// DNSHeader is the first 12 bytes of every DNS message.
//
//	Byte 0-1  : ID
//	Byte 2-3  : Flags (QR, RD, RA, RCODE ...)
//	Byte 4-5  : number of questions
//	Byte 6-7  : number of answers
//	Byte 8-9  : (authority count, unused here)
//	Byte 10-11: (additional count, unused here)
type DNSHeader struct {
	ID      uint16
	Flags   uint16
	QDCount uint16 // question count
	ANCount uint16 // answer count
}

// DNSQuestion is what the client asks.
type DNSQuestion struct {
	Name  string // e.g. "example.com"
	Type  uint16 // 1=A, 5=CNAME, 28=AAAA
	Class uint16 // always 1 (IN = internet)
}

// DNSRecord is one answer entry.
type DNSRecord struct {
	Name  string
	Type  uint16
	Class uint16
	TTL   uint32 // seconds the client can cache this
	Data  []byte // for A record: 4 bytes IPv4 address
}

// DNSMessage holds a full parsed DNS packet.
type DNSMessage struct {
	Header    DNSHeader
	Questions []DNSQuestion
	Answers   []DNSRecord
}

// Parse reads raw UDP bytes and returns a DNSMessage.
func Parse(buf []byte) DNSMessage {
	var msg DNSMessage

	msg.Header.ID = binary.BigEndian.Uint16(buf[0:])
	msg.Header.Flags = binary.BigEndian.Uint16(buf[2:])
	msg.Header.QDCount = binary.BigEndian.Uint16(buf[4:])
	msg.Header.ANCount = binary.BigEndian.Uint16(buf[6:])

	offset := 12 // skip the 12-byte header

	for i := 0; i < int(msg.Header.QDCount); i++ {
		name, n := readName(buf, offset)
		offset = n
		qtype := binary.BigEndian.Uint16(buf[offset:])
		qclass := binary.BigEndian.Uint16(buf[offset+2:])
		offset += 4
		msg.Questions = append(msg.Questions, DNSQuestion{name, qtype, qclass})
	}

	// Read answer records
	for i := 0; i < int(msg.Header.ANCount); i++ {
		name, n := readName(buf, offset)
		offset = n
		rtype := binary.BigEndian.Uint16(buf[offset:])
		rclass := binary.BigEndian.Uint16(buf[offset+2:])
		ttl := binary.BigEndian.Uint32(buf[offset+4:])
		rdLen := int(binary.BigEndian.Uint16(buf[offset+8:]))
		offset += 10
		data := make([]byte, rdLen)
		copy(data, buf[offset:offset+rdLen])
		offset += rdLen
		msg.Answers = append(msg.Answers, DNSRecord{name, rtype, rclass, ttl, data})
	}

	return msg
}

// BuildQuery constructs a raw DNS query packet to send to an upstream server.
// QR=0 (query), RD=1 (recursion desired) — no QR bit set.
func BuildQuery(id uint16, q DNSQuestion) []byte {
	var buf []byte
	buf = appendUint16(buf, id)
	buf = appendUint16(buf, 0x0100) // flags: RD=1 only
	buf = appendUint16(buf, 1)      // 1 question
	buf = appendUint16(buf, 0)      // 0 answers
	buf = appendUint16(buf, 0)      // 0 authority
	buf = appendUint16(buf, 0)      // 0 additional
	buf = writeName(buf, q.Name)
	buf = appendUint16(buf, q.Type)
	buf = appendUint16(buf, q.Class)
	return buf
}

// BuildResponse constructs a response packet given the original query and answers.
func BuildResponse(query DNSMessage, answers []DNSRecord) []byte {
	var buf []byte

	// Flags: copy query flags, set QR=1 (response), set RA=1 (recursion available)
	flags := query.Header.Flags | 0x8000 | 0x0080

	buf = appendUint16(buf, query.Header.ID)
	buf = appendUint16(buf, flags)
	buf = appendUint16(buf, uint16(len(query.Questions)))
	buf = appendUint16(buf, uint16(len(answers)))
	buf = appendUint16(buf, 0) // authority count
	buf = appendUint16(buf, 0) // additional count

	// Echo the question section back
	for _, q := range query.Questions {
		buf = writeName(buf, q.Name)
		buf = appendUint16(buf, q.Type)
		buf = appendUint16(buf, q.Class)
	}

	// Write each answer record
	for _, a := range answers {
		buf = writeName(buf, a.Name)
		buf = appendUint16(buf, a.Type)
		buf = appendUint16(buf, a.Class)
		buf = appendUint32(buf, a.TTL)
		buf = appendUint16(buf, uint16(len(a.Data)))
		buf = append(buf, a.Data...)
	}

	return buf
}

// readName decodes a DNS label-encoded name starting at offset.
//
// DNS stores "www.example.com" as:
//
//	[3] w w w [7] e x a m p l e [3] c o m [0]
//
// The [0] at the end marks the root and terminates the name.
func readName(buf []byte, offset int) (string, int) {
	var labels []string

	for {
		length := int(buf[offset])

		if length == 0 {
			offset++
			break
		}

		// Compression pointer: top 2 bits are 11 (0xC0)
		// The remaining 14 bits point to the real name elsewhere in the packet.
		if length&0xC0 == 0xC0 {
			ptr := int(binary.BigEndian.Uint16(buf[offset:]) & 0x3FFF)
			name, _ := readName(buf, ptr)
			return name, offset + 2
		}

		offset++
		labels = append(labels, string(buf[offset:offset+length]))
		offset += length
	}

	return strings.Join(labels, "."), offset
}

// writeName encodes a domain name into DNS label format.
func writeName(buf []byte, name string) []byte {
	for _, label := range strings.Split(name, ".") {
		buf = append(buf, byte(len(label)))
		buf = append(buf, label...)
	}
	return append(buf, 0x00) // root terminator
}

func appendUint16(buf []byte, v uint16) []byte {
	return append(buf, byte(v>>8), byte(v))
}

func appendUint32(buf []byte, v uint32) []byte {
	return append(buf, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}
