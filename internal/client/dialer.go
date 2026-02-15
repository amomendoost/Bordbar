package client

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"github.com/bordbar/bordbar/internal/utils"
)

// HandleStream reads the target header from a stream and dials the target,
// then does bidirectional copy.
func HandleStream(stream net.Conn, defaultTarget string) {
	defer stream.Close()
	utils.Debug("HandleStream: reading target header...")

	target, err := readTargetHeader(stream)
	if err != nil {
		utils.Error("read target header: %v", err)
		return
	}
	utils.Info("HandleStream: target=%s", target)

	// If target is "forward" marker (0.0.0.0:0), use default target
	if target == "0.0.0.0:0" && defaultTarget != "" {
		target = defaultTarget
	}

	conn, err := net.Dial("tcp", target)
	if err != nil {
		utils.Error("dial target %s: %v", target, err)
		return
	}
	defer conn.Close()

	utils.Debug("stream -> %s connected", target)
	utils.BidirectionalCopy(stream, conn)
}

// readTargetHeader reads the target address header from a stream.
// Format: [1-byte type][1-byte proto][2-byte port][4-byte IPv4]
func readTargetHeader(conn net.Conn) (string, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(conn, header); err != nil {
		return "", fmt.Errorf("read header: %w", err)
	}

	// header[0] = type (1=IPv4)
	// header[1] = proto (0=TCP)
	port := binary.BigEndian.Uint16(header[2:4])
	ip := net.IP(header[4:8])

	return fmt.Sprintf("%s:%d", ip.String(), port), nil
}
