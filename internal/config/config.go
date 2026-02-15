package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration.
type Config struct {
	Mode    string `yaml:"mode"`    // "server" or "client"
	Profile string `yaml:"profile"` // "balanced", "aggressive", "latency", "gaming"

	// Server fields
	Listen string `yaml:"listen"` // e.g. "0.0.0.0:8553"
	Tunnel string `yaml:"tunnel"` // e.g. "0.0.0.0:4443"

	// Client fields
	Remote string `yaml:"remote"` // e.g. "server-ip:4443"
	Target string `yaml:"target"` // e.g. "127.0.0.1:2096"

	Transport   string         `yaml:"transport"`   // "tcpmux", "wsmux", "wssmux"
	PSK         string         `yaml:"psk"`          // Pre-shared key
	NoEncrypt   bool           `yaml:"no_encrypt"`   // Disable encryption (testing only)
	Maps        []PortMap      `yaml:"maps"`         // Port mappings (server)
	Paths       []string       `yaml:"paths"`        // WebSocket paths
	SMUX        SMUXConfig     `yaml:"smux"`         // SMUX tuning
	Advanced    AdvancedConfig `yaml:"advanced"`     // Advanced tuning
	Obfuscation ObfConfig      `yaml:"obfuscation"`  // Obfuscation settings
	TLS         TLSConfig      `yaml:"tls"`          // TLS settings (wssmux)
	Logging     LogConfig      `yaml:"logging"`      // Logging settings

	// Connection pool (client)
	Pool PoolConfig `yaml:"pool"`
}

type PortMap struct {
	Listen string `yaml:"listen"` // e.g. "0.0.0.0:8553"
	Target string `yaml:"target"` // e.g. "127.0.0.1:2096"
}

type SMUXConfig struct {
	Version        int `yaml:"version"`          // 1 or 2
	MaxFrameSize   int `yaml:"max_frame_size"`
	MaxReceiveBuffer int `yaml:"max_receive_buffer"`
	MaxStreamBuffer  int `yaml:"max_stream_buffer"`
	KeepAliveInterval int `yaml:"keepalive_interval"` // seconds
	KeepAliveTimeout  int `yaml:"keepalive_timeout"`  // seconds
}

type AdvancedConfig struct {
	KeepAlive    int  `yaml:"keepalive"`     // TCP keepalive seconds
	NoDelay      bool `yaml:"nodelay"`
	ReadBuffer   int  `yaml:"read_buffer"`   // bytes
	WriteBuffer  int  `yaml:"write_buffer"`  // bytes
	FlushInterval int `yaml:"flush_interval"` // milliseconds
}

type ObfConfig struct {
	Enabled    bool `yaml:"enabled"`
	MinPadding int  `yaml:"min_padding"`
	MaxPadding int  `yaml:"max_padding"`
	TimingMin  int  `yaml:"timing_min"` // microseconds
	TimingMax  int  `yaml:"timing_max"` // microseconds
}

type TLSConfig struct {
	CertFile string `yaml:"cert_file"`
	KeyFile  string `yaml:"key_file"`
	SNI      string `yaml:"sni"`
	Insecure bool   `yaml:"insecure"`
}

type LogConfig struct {
	Level string `yaml:"level"` // "debug", "info", "warn", "error"
}

type PoolConfig struct {
	Size       int `yaml:"size"`        // number of connections
	MaxStreams int `yaml:"max_streams"` // max streams per connection
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	ApplyProfile(cfg)
	ApplyDefaults(cfg)

	if err := Validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func ApplyDefaults(cfg *Config) {
	if cfg.Transport == "" {
		cfg.Transport = "tcpmux"
	}
	if cfg.SMUX.Version == 0 {
		cfg.SMUX.Version = 1
	}
	if cfg.SMUX.MaxFrameSize == 0 {
		cfg.SMUX.MaxFrameSize = 32768
	}
	if cfg.SMUX.MaxReceiveBuffer == 0 {
		cfg.SMUX.MaxReceiveBuffer = 4194304
	}
	if cfg.SMUX.MaxStreamBuffer == 0 {
		cfg.SMUX.MaxStreamBuffer = 2097152
	}
	if cfg.SMUX.KeepAliveInterval == 0 {
		cfg.SMUX.KeepAliveInterval = 10
	}
	if cfg.SMUX.KeepAliveTimeout == 0 {
		cfg.SMUX.KeepAliveTimeout = 30
	}
	if cfg.Advanced.KeepAlive == 0 {
		cfg.Advanced.KeepAlive = 30
	}
	if cfg.Advanced.ReadBuffer == 0 {
		cfg.Advanced.ReadBuffer = 4194304
	}
	if cfg.Advanced.WriteBuffer == 0 {
		cfg.Advanced.WriteBuffer = 4194304
	}
	if cfg.Pool.Size == 0 {
		cfg.Pool.Size = 3
	}
	if cfg.Pool.MaxStreams == 0 {
		cfg.Pool.MaxStreams = 100
	}
	if cfg.Obfuscation.MinPadding == 0 && cfg.Obfuscation.Enabled {
		cfg.Obfuscation.MinPadding = 16
	}
	if cfg.Obfuscation.MaxPadding == 0 && cfg.Obfuscation.Enabled {
		cfg.Obfuscation.MaxPadding = 128
	}
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = "info"
	}
}
