package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
)

const (
	nonceSize   = 12
	tagSize     = 16
	lengthSize  = 2
	maxPayload  = 65535 - nonceSize - tagSize
)

// EncryptedConn wraps a net.Conn with AES-256-GCM encryption.
// Frame format: [2-byte length][12-byte nonce][ciphertext + 16-byte GCM tag]
type EncryptedConn struct {
	net.Conn
	aead    cipher.AEAD
	readMu  sync.Mutex
	writeMu sync.Mutex
	readBuf []byte
}

func WrapConn(conn net.Conn, key []byte) (net.Conn, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm: %w", err)
	}
	return &EncryptedConn{
		Conn: conn,
		aead: aead,
	}, nil
}

func (c *EncryptedConn) Read(b []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()

	// Return buffered data first
	if len(c.readBuf) > 0 {
		n := copy(b, c.readBuf)
		c.readBuf = c.readBuf[n:]
		return n, nil
	}

	// Read frame length
	lenBuf := make([]byte, lengthSize)
	if _, err := io.ReadFull(c.Conn, lenBuf); err != nil {
		return 0, err
	}
	frameLen := int(binary.BigEndian.Uint16(lenBuf))

	// Read nonce + ciphertext
	frame := make([]byte, frameLen)
	if _, err := io.ReadFull(c.Conn, frame); err != nil {
		return 0, err
	}

	if frameLen < nonceSize+tagSize {
		return 0, fmt.Errorf("frame too short: %d", frameLen)
	}

	nonce := frame[:nonceSize]
	ciphertext := frame[nonceSize:]

	plaintext, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return 0, fmt.Errorf("decrypt: %w", err)
	}

	n := copy(b, plaintext)
	if n < len(plaintext) {
		c.readBuf = make([]byte, len(plaintext)-n)
		copy(c.readBuf, plaintext[n:])
	}
	return n, nil
}

func (c *EncryptedConn) Write(b []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	total := 0
	for len(b) > 0 {
		chunk := b
		if len(chunk) > maxPayload {
			chunk = chunk[:maxPayload]
		}

		nonce := make([]byte, nonceSize)
		if _, err := rand.Read(nonce); err != nil {
			return total, fmt.Errorf("nonce: %w", err)
		}

		ciphertext := c.aead.Seal(nil, nonce, chunk, nil)
		frameLen := nonceSize + len(ciphertext)

		frame := make([]byte, lengthSize+frameLen)
		binary.BigEndian.PutUint16(frame[:lengthSize], uint16(frameLen))
		copy(frame[lengthSize:], nonce)
		copy(frame[lengthSize+nonceSize:], ciphertext)

		if _, err := c.Conn.Write(frame); err != nil {
			return total, err
		}

		total += len(chunk)
		b = b[len(chunk):]
	}
	return total, nil
}
