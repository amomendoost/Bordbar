package obfuscation

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"math/big"
	"net"
	"sync"
	"time"

	"github.com/bordbar/bordbar/internal/config"
)

// Frame format:
// [1-byte flags][2-byte padding_len][padding][2-byte data_len][data]

const (
	flagPadding = 0x01
)

// ObfuscatedConn wraps a net.Conn with padding and timing jitter.
type ObfuscatedConn struct {
	net.Conn
	cfg     config.ObfConfig
	readMu  sync.Mutex
	writeMu sync.Mutex
	readBuf []byte
}

func WrapConn(conn net.Conn, cfg config.ObfConfig) net.Conn {
	if !cfg.Enabled {
		return conn
	}
	return &ObfuscatedConn{
		Conn: conn,
		cfg:  cfg,
	}
}

func (c *ObfuscatedConn) Read(b []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()

	if len(c.readBuf) > 0 {
		n := copy(b, c.readBuf)
		c.readBuf = c.readBuf[n:]
		return n, nil
	}

	// Read flags
	flags := make([]byte, 1)
	if _, err := io.ReadFull(c.Conn, flags); err != nil {
		return 0, err
	}

	// Read padding length and skip padding
	padLenBuf := make([]byte, 2)
	if _, err := io.ReadFull(c.Conn, padLenBuf); err != nil {
		return 0, err
	}
	padLen := int(binary.BigEndian.Uint16(padLenBuf))
	if padLen > 0 {
		if _, err := io.CopyN(io.Discard, c.Conn, int64(padLen)); err != nil {
			return 0, err
		}
	}

	// Read data length
	dataLenBuf := make([]byte, 2)
	if _, err := io.ReadFull(c.Conn, dataLenBuf); err != nil {
		return 0, err
	}
	dataLen := int(binary.BigEndian.Uint16(dataLenBuf))

	if dataLen == 0 {
		// Dummy padding frame — recurse to read next real frame
		return c.Read(b)
	}

	data := make([]byte, dataLen)
	if _, err := io.ReadFull(c.Conn, data); err != nil {
		return 0, err
	}

	n := copy(b, data)
	if n < len(data) {
		c.readBuf = append(c.readBuf, data[n:]...)
	}
	return n, nil
}

func (c *ObfuscatedConn) Write(b []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	// Apply timing jitter
	if c.cfg.TimingMin > 0 && c.cfg.TimingMax > 0 {
		jitter := randInt(c.cfg.TimingMin, c.cfg.TimingMax)
		time.Sleep(time.Duration(jitter) * time.Microsecond)
	}

	padLen := randInt(c.cfg.MinPadding, c.cfg.MaxPadding)
	padding := make([]byte, padLen)
	rand.Read(padding)

	// Build frame
	frame := make([]byte, 1+2+padLen+2+len(b))
	frame[0] = flagPadding

	binary.BigEndian.PutUint16(frame[1:3], uint16(padLen))
	copy(frame[3:3+padLen], padding)

	binary.BigEndian.PutUint16(frame[3+padLen:5+padLen], uint16(len(b)))
	copy(frame[5+padLen:], b)

	_, err := c.Conn.Write(frame)
	if err != nil {
		return 0, fmt.Errorf("obfuscation write: %w", err)
	}
	return len(b), nil
}

func randInt(min, max int) int {
	if min >= max {
		return min
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		return min
	}
	return min + int(n.Int64())
}
