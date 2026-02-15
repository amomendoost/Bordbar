package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net"
	"time"

	"golang.org/x/crypto/hkdf"
)

// DeriveKey derives a 32-byte AES-256 key from a PSK using HKDF-SHA256.
func DeriveKey(psk string) ([]byte, error) {
	salt := []byte("bordbar-v1-salt")
	info := []byte("bordbar-v1-key")

	hkdfReader := hkdf.New(sha256.New, []byte(psk), salt, info)
	key := make([]byte, 32)
	if _, err := io.ReadFull(hkdfReader, key); err != nil {
		return nil, fmt.Errorf("key derivation failed: %w", err)
	}
	return key, nil
}

// PSKAuth performs the client-side PSK authentication handshake.
// Sends: [32-byte HMAC][8-byte timestamp]
func PSKAuth(conn net.Conn, psk string) error {
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	defer conn.SetDeadline(time.Time{})

	ts := make([]byte, 8)
	binary.BigEndian.PutUint64(ts, uint64(time.Now().Unix()))

	mac := hmac.New(sha256.New, []byte(psk))
	mac.Write(ts)
	sig := mac.Sum(nil)

	buf := make([]byte, 40) // 32 + 8
	copy(buf[:32], sig)
	copy(buf[32:], ts)

	if _, err := conn.Write(buf); err != nil {
		return fmt.Errorf("psk auth write: %w", err)
	}

	resp := make([]byte, 1)
	if _, err := io.ReadFull(conn, resp); err != nil {
		return fmt.Errorf("psk auth read: %w", err)
	}
	if resp[0] != 0x01 {
		return fmt.Errorf("psk auth rejected")
	}
	return nil
}

// PSKVerify performs the server-side PSK verification.
// Reads: [32-byte HMAC][8-byte timestamp], replies [0x01] or closes.
func PSKVerify(conn net.Conn, psk string, maxSkew time.Duration) error {
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	defer conn.SetDeadline(time.Time{})

	buf := make([]byte, 40)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return fmt.Errorf("psk verify read: %w", err)
	}

	sig := buf[:32]
	ts := buf[32:]

	timestamp := int64(binary.BigEndian.Uint64(ts))
	now := time.Now().Unix()
	diff := now - timestamp
	if diff < 0 {
		diff = -diff
	}
	if diff > int64(math.Ceil(maxSkew.Seconds())) {
		conn.Close()
		return fmt.Errorf("psk verify: timestamp skew %ds exceeds max %v", diff, maxSkew)
	}

	mac := hmac.New(sha256.New, []byte(psk))
	mac.Write(ts)
	expected := mac.Sum(nil)

	if !hmac.Equal(sig, expected) {
		conn.Close()
		return fmt.Errorf("psk verify: HMAC mismatch")
	}

	if _, err := conn.Write([]byte{0x01}); err != nil {
		return fmt.Errorf("psk verify write: %w", err)
	}
	return nil
}
