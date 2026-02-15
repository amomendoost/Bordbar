package server

import (
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/bordbar/bordbar/internal/utils"
	"github.com/xtaci/smux"
)

// SessionManager manages SMUX sessions from tunnel clients using round-robin.
type SessionManager struct {
	mu       sync.RWMutex
	sessions []*smux.Session
	index    int
}

func NewSessionManager() *SessionManager {
	return &SessionManager{}
}

func (sm *SessionManager) Add(session *smux.Session) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.sessions = append(sm.sessions, session)
	utils.Info("session added, total: %d", len(sm.sessions))
}

func (sm *SessionManager) Remove(session *smux.Session) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	for i, s := range sm.sessions {
		if s == session {
			sm.sessions = append(sm.sessions[:i], sm.sessions[i+1:]...)
			utils.Info("session removed, total: %d", len(sm.sessions))
			return
		}
	}
}

// OpenStream opens a new SMUX stream using round-robin with a timeout.
func (sm *SessionManager) OpenStream() (net.Conn, error) {
	sm.mu.Lock()

	// Clean dead sessions
	alive := sm.sessions[:0]
	for _, s := range sm.sessions {
		if !s.IsClosed() {
			alive = append(alive, s)
		}
	}
	sm.sessions = alive

	if len(sm.sessions) == 0 {
		sm.mu.Unlock()
		return nil, fmt.Errorf("no active sessions")
	}

	// Collect sessions to try
	tries := len(sm.sessions)
	toTry := make([]*smux.Session, tries)
	for i := 0; i < tries; i++ {
		idx := sm.index % len(sm.sessions)
		sm.index++
		toTry[i] = sm.sessions[idx]
	}
	sm.mu.Unlock()

	// Try each session with a timeout
	for _, s := range toTry {
		stream, err := openStreamTimeout(s, 3*time.Second)
		if err == nil {
			return stream, nil
		}
		utils.Warn("stream open failed: %v", err)
	}

	return nil, fmt.Errorf("all sessions exhausted")
}

// openStreamTimeout opens a stream with a deadline.
func openStreamTimeout(session *smux.Session, timeout time.Duration) (net.Conn, error) {
	type result struct {
		stream *smux.Stream
		err    error
	}
	ch := make(chan result, 1)
	go func() {
		s, err := session.OpenStream()
		ch <- result{s, err}
	}()

	select {
	case r := <-ch:
		return r.stream, r.err
	case <-time.After(timeout):
		return nil, fmt.Errorf("open stream timeout")
	}
}

func (sm *SessionManager) Count() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.sessions)
}
