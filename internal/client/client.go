package client

import (
	"time"

	"github.com/bordbar/bordbar/internal/config"
	"github.com/bordbar/bordbar/internal/crypto"
	"github.com/bordbar/bordbar/internal/transport"
	"github.com/bordbar/bordbar/internal/utils"
	"github.com/xtaci/smux"
)

type Client struct {
	cfg       *config.Config
	transport transport.Transport
	key       []byte
}

func New(cfg *config.Config) (*Client, error) {
	key, err := crypto.DeriveKey(cfg.PSK)
	if err != nil {
		return nil, err
	}
	return &Client{
		cfg:       cfg,
		transport: transport.New(cfg),
		key:       key,
	}, nil
}

func (c *Client) Run() error {
	smuxCfg := c.smuxConfig()
	backoff := utils.NewBackoff(time.Second, 30*time.Second, 0)

	for {
		err := c.connectAndServe(smuxCfg)
		if err != nil {
			utils.Error("session error: %v", err)
		}
		delay := backoff.Next()
		utils.Info("reconnecting in %v...", delay)
		time.Sleep(delay)
	}
}

func (c *Client) connectAndServe(smuxCfg *smux.Config) error {
	utils.Info("connecting to %s (transport: %s)", c.cfg.Remote, c.cfg.Transport)

	pool := NewPool(c.cfg, c.transport, c.key, smuxCfg)
	go pool.Maintain()

	utils.Info("client ready, accepting streams")
	for {
		stream, err := pool.AcceptStream()
		if err != nil {
			return err
		}
		go HandleStream(stream, c.cfg.Target)
	}
}

func (c *Client) smuxConfig() *smux.Config {
	cfg := smux.DefaultConfig()
	cfg.Version = c.cfg.SMUX.Version
	cfg.MaxFrameSize = c.cfg.SMUX.MaxFrameSize
	cfg.MaxReceiveBuffer = c.cfg.SMUX.MaxReceiveBuffer
	cfg.MaxStreamBuffer = c.cfg.SMUX.MaxStreamBuffer
	cfg.KeepAliveInterval = time.Duration(c.cfg.SMUX.KeepAliveInterval) * time.Second
	cfg.KeepAliveTimeout = time.Duration(c.cfg.SMUX.KeepAliveTimeout) * time.Second
	return cfg
}
