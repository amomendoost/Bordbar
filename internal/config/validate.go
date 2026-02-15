package config

import "fmt"

func Validate(cfg *Config) error {
	if cfg.Mode != "server" && cfg.Mode != "client" {
		return fmt.Errorf("mode must be 'server' or 'client', got %q", cfg.Mode)
	}

	if cfg.PSK == "" {
		return fmt.Errorf("psk is required")
	}

	switch cfg.Transport {
	case "tcpmux", "wsmux", "wssmux":
	default:
		return fmt.Errorf("transport must be 'tcpmux', 'wsmux', or 'wssmux', got %q", cfg.Transport)
	}

	if cfg.Mode == "server" {
		if cfg.Tunnel == "" {
			return fmt.Errorf("tunnel address is required for server mode")
		}
		if len(cfg.Maps) == 0 && cfg.Listen == "" {
			return fmt.Errorf("at least one port map or listen address is required for server mode")
		}
	}

	if cfg.Mode == "client" {
		if cfg.Remote == "" {
			return fmt.Errorf("remote address is required for client mode")
		}
		if cfg.Target == "" {
			return fmt.Errorf("target address is required for client mode")
		}
	}

	if cfg.Transport == "wssmux" {
		if cfg.Mode == "server" && (cfg.TLS.CertFile == "" || cfg.TLS.KeyFile == "") {
			return fmt.Errorf("tls cert_file and key_file are required for wssmux server")
		}
	}

	if cfg.Transport == "wsmux" || cfg.Transport == "wssmux" {
		if len(cfg.Paths) == 0 {
			cfg.Paths = []string{"/ws"}
		}
	}

	if cfg.SMUX.Version != 1 && cfg.SMUX.Version != 2 {
		return fmt.Errorf("smux version must be 1 or 2, got %d", cfg.SMUX.Version)
	}

	return nil
}
