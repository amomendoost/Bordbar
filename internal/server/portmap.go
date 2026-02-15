package server

import (
	"encoding/binary"
	"net"
	"time"

	"github.com/bordbar/bordbar/internal/config"
	"github.com/bordbar/bordbar/internal/utils"
)

// PortMapper listens on local ports and forwards connections through SMUX streams.
type PortMapper struct {
	maps    []config.PortMap
	sm      *SessionManager
}

func NewPortMapper(maps []config.PortMap, sm *SessionManager) *PortMapper {
	return &PortMapper{
		maps: maps,
		sm:   sm,
	}
}

func (pm *PortMapper) Start() error {
	for _, m := range pm.maps {
		m := m
		ln, err := net.Listen("tcp", m.Listen)
		if err != nil {
			return err
		}
		utils.Info("port map: %s -> %s", m.Listen, m.Target)
		go pm.acceptLoop(ln, m.Target)
	}
	return nil
}

func (pm *PortMapper) acceptLoop(ln net.Listener, target string) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			utils.Error("port map accept: %v", err)
			return
		}
		go pm.handleConn(conn, target)
	}
}

func (pm *PortMapper) handleConn(conn net.Conn, target string) {
	defer conn.Close()

	// Retry stream open up to 3 times (handles session reconnection)
	var stream net.Conn
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		stream, err = pm.sm.OpenStream()
		if err == nil {
			break
		}
		utils.Warn("port map open stream (attempt %d): %v", attempt+1, err)
		time.Sleep(time.Duration(attempt+1) * time.Second)
	}
	if err != nil {
		utils.Error("port map open stream failed after retries: %v", err)
		return
	}
	defer stream.Close()

	// Send target address header to client
	if err := writeTargetHeader(stream, target); err != nil {
		utils.Error("port map write header: %v", err)
		return
	}

	utils.Debug("port map: stream opened for %s from %s", target, conn.RemoteAddr())
	utils.BidirectionalCopy(conn, stream)
}

// writeTargetHeader writes the target address header.
// Format: [1-byte type=1 (IPv4)][1-byte proto=0 (TCP)][2-byte port][4-byte IPv4]
func writeTargetHeader(conn net.Conn, target string) error {
	host, portStr, err := net.SplitHostPort(target)
	if err != nil {
		return err
	}

	ip := net.ParseIP(host)
	if ip == nil {
		// Resolve hostname
		addrs, err := net.LookupHost(host)
		if err != nil {
			return err
		}
		ip = net.ParseIP(addrs[0])
	}
	ip4 := ip.To4()
	if ip4 == nil {
		ip4 = []byte{127, 0, 0, 1}
	}

	port, err := net.LookupPort("tcp", portStr)
	if err != nil {
		return err
	}

	header := make([]byte, 8)
	header[0] = 0x01 // IPv4
	header[1] = 0x00 // TCP
	binary.BigEndian.PutUint16(header[2:4], uint16(port))
	copy(header[4:8], ip4)

	_, err = conn.Write(header)
	return err
}
