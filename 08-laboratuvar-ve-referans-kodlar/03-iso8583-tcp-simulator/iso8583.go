package iso8583

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
)

type fieldType int

const (
	fixedField fieldType = iota
	llvarField           // 2-digit ASCII length prefix
)

type fieldSpec struct {
	ftype  fieldType
	length int // fixed length, or max length for LLVAR
}

// Supported ISO 8583:1987 Data Elements
var specs = map[int]fieldSpec{
	2:  {ftype: llvarField, length: 19}, // PAN
	3:  {ftype: fixedField, length: 6},  // Processing Code
	4:  {ftype: fixedField, length: 12}, // Transaction Amount (minor units)
	7:  {ftype: fixedField, length: 10}, // Transmission Date & Time (MMDDhhmmss)
	11: {ftype: fixedField, length: 6},  // STAN
	38: {ftype: fixedField, length: 6},  // Authorization Identification Response
	39: {ftype: fixedField, length: 2},  // Response Code
	41: {ftype: fixedField, length: 8},  // Card Acceptor Terminal ID
	49: {ftype: fixedField, length: 3},  // Currency Code (ISO 4217 numeric, e.g. 949 = TRY)
}

// Message represents an ISO 8583 message with 4-byte MTI, 8-byte binary Primary Bitmap, and DE fields.
type Message struct {
	MTI    string
	Fields map[int]string
}

func NewMessage(mti string) *Message {
	return &Message{
		MTI:    mti,
		Fields: make(map[int]string),
	}
}

// Pack encodes the message into raw bytes: [MTI (4B)][Primary Bitmap (8B)][Data Elements...]
func (m *Message) Pack() ([]byte, error) {
	if len(m.MTI) != 4 {
		return nil, fmt.Errorf("invalid MTI length: %q", m.MTI)
	}

	var bitmap uint64
	keys := make([]int, 0, len(m.Fields))
	for de := range m.Fields {
		if _, ok := specs[de]; !ok {
			return nil, fmt.Errorf("unsupported DE %d", de)
		}
		keys = append(keys, de)
		// ISO 8583 bit 1 is MSB (bit 63), bit 64 is LSB (bit 0)
		bitmap |= 1 << uint(64-de)
	}
	sort.Ints(keys)

	buf := make([]byte, 0, 128)
	buf = append(buf, []byte(m.MTI)...)

	var bmBytes [8]byte
	binary.BigEndian.PutUint64(bmBytes[:], bitmap)
	buf = append(buf, bmBytes[:]...)

	for _, de := range keys {
		spec := specs[de]
		val := m.Fields[de]
		switch spec.ftype {
		case fixedField:
			if len(val) != spec.length {
				return nil, fmt.Errorf("DE%d expects fixed length %d, got %d (%q)", de, spec.length, len(val), val)
			}
			buf = append(buf, []byte(val)...)
		case llvarField:
			if len(val) > spec.length || len(val) > 99 {
				return nil, fmt.Errorf("DE%d exceeds max LLVAR length %d", de, spec.length)
			}
			buf = append(buf, []byte(fmt.Sprintf("%02d%s", len(val), val))...)
		}
	}
	return buf, nil
}

// Unpack parses raw ISO 8583 bytes into a Message.
func Unpack(raw []byte) (*Message, error) {
	if len(raw) < 12 {
		return nil, errors.New("raw ISO 8583 packet too short")
	}
	msg := NewMessage(string(raw[0:4]))
	bitmap := binary.BigEndian.Uint64(raw[4:12])
	offset := 12

	for de := 2; de <= 64; de++ {
		if (bitmap & (1 << uint(64-de))) == 0 {
			continue
		}
		spec, ok := specs[de]
		if !ok {
			return nil, fmt.Errorf("unsupported DE %d in incoming bitmap", de)
		}
		switch spec.ftype {
		case fixedField:
			if offset+spec.length > len(raw) {
				return nil, fmt.Errorf("truncated fixed field DE%d", de)
			}
			msg.Fields[de] = string(raw[offset : offset+spec.length])
			offset += spec.length
		case llvarField:
			if offset+2 > len(raw) {
				return nil, fmt.Errorf("truncated LLVAR header DE%d", de)
			}
			n, err := strconv.Atoi(string(raw[offset : offset+2]))
			if err != nil {
				return nil, fmt.Errorf("invalid LLVAR length for DE%d: %w", de, err)
			}
			offset += 2
			if offset+n > len(raw) {
				return nil, fmt.Errorf("truncated LLVAR value DE%d", de)
			}
			msg.Fields[de] = string(raw[offset : offset+n])
			offset += n
		}
	}
	return msg, nil
}

// WriteFramed writes a 2-byte big-endian length prefix followed by the packed ISO 8583 payload.
func WriteFramed(w io.Writer, msg *Message) error {
	payload, err := msg.Pack()
	if err != nil {
		return err
	}
	var hdr [2]byte
	binary.BigEndian.PutUint16(hdr[:], uint16(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(payload)
	return err
}

// ReadFramed reads a 2-byte big-endian length-prefixed ISO 8583 message from a TCP stream.
func ReadFramed(r io.Reader) (*Message, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint16(hdr[:])
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return Unpack(payload)
}

// SwitchServer is a mini Issuer Switch listening on raw TCP for ISO 8583 messages.
type SwitchServer struct {
	mu       sync.Mutex
	cards    map[string]int64 // PAN -> available balance (minor units)
	authSeq  atomic.Int64
	listener net.Listener
}

func NewSwitchServer(initialCards map[string]int64) *SwitchServer {
	c := make(map[string]int64, len(initialCards))
	for pan, bal := range initialCards {
		c[pan] = bal
	}
	return &SwitchServer{cards: c}
}

func (s *SwitchServer) CardBalance(pan string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cards[pan]
}

// Start binds a TCP listener (use "127.0.0.1:0" for ephemeral test port) and serves connections.
func (s *SwitchServer) Start(addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	s.listener = ln
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handleConn(conn)
		}
	}()
	return ln.Addr().String(), nil
}

func (s *SwitchServer) Close() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

func (s *SwitchServer) handleConn(conn net.Conn) {
	defer conn.Close()
	for {
		req, err := ReadFramed(conn)
		if err != nil {
			return
		}
		resp := s.process(req)
		if err := WriteFramed(conn, resp); err != nil {
			return
		}
	}
}

func (s *SwitchServer) process(req *Message) *Message {
	switch req.MTI {
	case "0800": // Network Management Echo Test
		resp := NewMessage("0810")
		resp.Fields[7] = req.Fields[7]
		resp.Fields[11] = req.Fields[11]
		resp.Fields[39] = "00"
		return resp

	case "0100": // Authorization Request
		resp := NewMessage("0110")
		for _, de := range []int{2, 3, 4, 7, 11, 41, 49} {
			if v, ok := req.Fields[de]; ok {
				resp.Fields[de] = v
			}
		}

		pan := req.Fields[2]
		amount, err := strconv.ParseInt(req.Fields[4], 10, 64)
		if err != nil || amount <= 0 {
			resp.Fields[39] = "13" // Invalid Amount
			return resp
		}

		s.mu.Lock()
		bal, exists := s.cards[pan]
		if !exists {
			s.mu.Unlock()
			resp.Fields[39] = "14" // Invalid Card Number
			return resp
		}
		if bal < amount {
			s.mu.Unlock()
			resp.Fields[39] = "51" // Insufficient Funds
			return resp
		}
		s.cards[pan] = bal - amount
		s.mu.Unlock()

		resp.Fields[38] = fmt.Sprintf("A%05d", s.authSeq.Add(1))
		resp.Fields[39] = "00" // Approved
		return resp

	case "0400": // Reversal Request
		resp := NewMessage("0410")
		for _, de := range []int{2, 3, 4, 7, 11, 41, 49} {
			if v, ok := req.Fields[de]; ok {
				resp.Fields[de] = v
			}
		}
		pan := req.Fields[2]
		amount, err := strconv.ParseInt(req.Fields[4], 10, 64)
		if err != nil || amount <= 0 {
			resp.Fields[39] = "13"
			return resp
		}
		s.mu.Lock()
		if _, exists := s.cards[pan]; !exists {
			s.mu.Unlock()
			resp.Fields[39] = "14"
			return resp
		}
		s.cards[pan] += amount
		s.mu.Unlock()

		resp.Fields[39] = "00"
		return resp

	default:
		resp := NewMessage("0110")
		resp.Fields[39] = "05" // Do Not Honor
		return resp
	}
}

// SendTCP connects to a SwitchServer, sends a framed ISO 8583 message, and returns the response.
func SendTCP(addr string, req *Message) (*Message, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := WriteFramed(conn, req); err != nil {
		return nil, err
	}
	return ReadFramed(conn)
}
