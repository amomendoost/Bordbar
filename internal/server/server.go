package server

import (
	"net"
	"time"

	"github.com/bordbar/bordbar/internal/config"
	"github.com/bordbar/bordbar/internal/crypto"
	"github.com/bordbar/bordbar/internal/obfuscation"
	"github.com/bordbar/bordbar/internal/transport"
	"github.com/bordbar/bordbar/internal/utils"
	"github.com/xtaci/smux"
)

type Server struct {
	cfg       *config.Config
	transport transport.Transport
	sm        *SessionManager
	key       []byte
}

func New(cfg *config.Config) (*Server, error) {
	key, err := crypto.DeriveKey(cfg.PSK)
	if err != nil {
		return nil, err
	}
	return &Server{
		cfg:       cfg,
		transport: transport.New(cfg),
		sm:        NewSessionManager(),
		key:       key,
	}, nil
}

func (s *Server) Run() error {
	// Start port mappers
	if len(s.cfg.Maps) > 0 {
		pm := NewPortMapper(s.cfg.Maps, s.sm)
		if err := pm.Start(); err != nil {
			return err
		}
	}

	// If listen is set but no maps, use listen + target as single map
	if s.cfg.Listen != "" && len(s.cfg.Maps) == 0 {
		singleMap := []config.PortMap{{Listen: s.cfg.Listen, Target: "forward"}}
		pm := NewPortMapper(singleMap, s.sm)
		if err := pm.Start(); err != nil {
			return err
		}
	}

	// Start tunnel listener
	utils.Info("tunnel listening on %s (transport: %s)", s.cfg.Tunnel, s.cfg.Transport)
	ln, err := s.transport.Listen(s.cfg.Tunnel)
	if err != nil {
		return err
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			utils.Error("tunnel accept: %v", err)
			continue
		}
		go s.handleTunnelConn(conn)
	}
}

func (s *Server) handleTunnelConn(conn net.Conn) {
	remote := conn.RemoteAddr().String()
	utils.Info("tunnel connection from %s", remote)

	// TCP options
	utils.SetTCPOptions(conn, time.Duration(s.cfg.Advanced.KeepAlive)*time.Second, s.cfg.Advanced.NoDelay)

	// PSK auth
	if err := crypto.PSKVerify(conn, s.cfg.PSK, 120*time.Second); err != nil {
		utils.Warn("auth failed from %s: %v", remote, err)
		conn.Close()
		return
	}
	utils.Info("auth OK from %s", remote)

	// Encryption layer
	var tunnelConn net.Conn = conn
	if !s.cfg.NoEncrypt {
		encConn, err := crypto.WrapConn(conn, s.key)
		if err != nil {
			utils.Error("encryption setup failed: %v", err)
			conn.Close()
			return
		}
		tunnelConn = encConn
	}

	// Obfuscation layer
	obfConn := obfuscation.WrapConn(tunnelConn, s.cfg.Obfuscation)

	// SMUX session
	smuxCfg := s.smuxConfig()
	session, err := smux.Server(obfConn, smuxCfg)
	if err != nil {
		utils.Error("smux server setup failed: %v", err)
		obfConn.Close()
		return
	}

	s.sm.Add(session)
	defer func() {
		s.sm.Remove(session)
		session.Close()
		utils.Info("tunnel session closed from %s", remote)
	}()

	// Keep session alive — block until session closes
	<-session.CloseChan()
}

func (s *Server) smuxConfig() *smux.Config {
	cfg := smux.DefaultConfig()
	cfg.Version = s.cfg.SMUX.Version
	cfg.MaxFrameSize = s.cfg.SMUX.MaxFrameSize
	cfg.MaxReceiveBuffer = s.cfg.SMUX.MaxReceiveBuffer
	cfg.MaxStreamBuffer = s.cfg.SMUX.MaxStreamBuffer
	cfg.KeepAliveInterval = time.Duration(s.cfg.SMUX.KeepAliveInterval) * time.Second
	cfg.KeepAliveTimeout = time.Duration(s.cfg.SMUX.KeepAliveTimeout) * time.Second
	return cfg
}
