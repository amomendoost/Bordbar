package client

import (
	"net"
	"sync"
	"time"

	"github.com/bordbar/bordbar/internal/config"
	"github.com/bordbar/bordbar/internal/crypto"
	"github.com/bordbar/bordbar/internal/obfuscation"
	"github.com/bordbar/bordbar/internal/transport"
	"github.com/bordbar/bordbar/internal/utils"
	"github.com/xtaci/smux"
)

// Pool manages a pool of SMUX sessions to the server.
type Pool struct {
	mu        sync.RWMutex
	sessions  []*smux.Session
	cfg       *config.Config
	transport transport.Transport
	key       []byte
	smuxCfg   *smux.Config
	streamCh  chan net.Conn
	tracked   map[*smux.Session]bool
}

func NewPool(cfg *config.Config, tr transport.Transport, key []byte, smuxCfg *smux.Config) *Pool {
	return &Pool{
		cfg:       cfg,
		transport: tr,
		key:       key,
		smuxCfg:   smuxCfg,
		streamCh:  make(chan net.Conn, 256),
		tracked:   make(map[*smux.Session]bool),
	}
}

// Maintain keeps the pool at the desired size and starts accept goroutines.
func (p *Pool) Maintain() {
	for {
		p.mu.Lock()
		// Clean dead sessions
		alive := p.sessions[:0]
		for _, s := range p.sessions {
			if !s.IsClosed() {
				alive = append(alive, s)
			} else {
				delete(p.tracked, s)
			}
		}
		p.sessions = alive
		current := len(p.sessions)
		p.mu.Unlock()

		needed := p.cfg.Pool.Size - current
		for i := 0; i < needed; i++ {
			session, err := p.createSession()
			if err != nil {
				utils.Warn("pool: create session failed: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}
			p.mu.Lock()
			p.sessions = append(p.sessions, session)
			// Start a dedicated accept goroutine for this session
			if !p.tracked[session] {
				p.tracked[session] = true
				go p.acceptLoop(session)
			}
			p.mu.Unlock()
			utils.Info("pool: session added (%d/%d)", current+i+1, p.cfg.Pool.Size)
		}

		time.Sleep(3 * time.Second)
	}
}

// acceptLoop accepts streams from a single session and sends them to the channel.
func (p *Pool) acceptLoop(session *smux.Session) {
	utils.Debug("acceptLoop started for session %p", session)
	for {
		stream, err := session.AcceptStream()
		if err != nil {
			utils.Warn("acceptLoop: session %p error: %v", session, err)
			return
		}
		utils.Debug("acceptLoop: got stream from session %p", session)
		p.streamCh <- stream
	}
}

func (p *Pool) createSession() (*smux.Session, error) {
	conn, err := p.transport.Dial(p.cfg.Remote)
	if err != nil {
		return nil, err
	}

	utils.SetTCPOptions(conn, time.Duration(p.cfg.Advanced.KeepAlive)*time.Second, p.cfg.Advanced.NoDelay)

	// PSK auth
	if err := crypto.PSKAuth(conn, p.cfg.PSK); err != nil {
		conn.Close()
		return nil, err
	}

	// Encryption
	var tunnelConn net.Conn = conn
	if !p.cfg.NoEncrypt {
		encConn, err := crypto.WrapConn(conn, p.key)
		if err != nil {
			conn.Close()
			return nil, err
		}
		tunnelConn = encConn
	}

	// Obfuscation
	obfConn := obfuscation.WrapConn(tunnelConn, p.cfg.Obfuscation)

	// SMUX client
	session, err := smux.Client(obfConn, p.smuxCfg)
	if err != nil {
		obfConn.Close()
		return nil, err
	}

	return session, nil
}

// AcceptStream accepts the next stream from any session in the pool.
func (p *Pool) AcceptStream() (net.Conn, error) {
	stream, ok := <-p.streamCh
	if !ok {
		return nil, net.ErrClosed
	}
	return stream, nil
}
