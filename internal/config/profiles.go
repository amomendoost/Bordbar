package config

// ApplyProfile applies a named performance profile to the config.
// Profile settings are applied before defaults, so explicit user values take precedence.
func ApplyProfile(cfg *Config) {
	switch cfg.Profile {
	case "balanced":
		applyBalanced(cfg)
	case "aggressive":
		applyAggressive(cfg)
	case "latency":
		applyLatency(cfg)
	case "gaming":
		applyGaming(cfg)
	}
}

func applyBalanced(cfg *Config) {
	setIfZero(&cfg.SMUX.MaxFrameSize, 32768)
	setIfZero(&cfg.SMUX.MaxReceiveBuffer, 4194304)
	setIfZero(&cfg.SMUX.MaxStreamBuffer, 2097152)
	setIfZero(&cfg.SMUX.KeepAliveInterval, 10)
	setIfZero(&cfg.SMUX.KeepAliveTimeout, 30)
	setIfZero(&cfg.Advanced.KeepAlive, 30)
	setIfZero(&cfg.Advanced.ReadBuffer, 4194304)
	setIfZero(&cfg.Advanced.WriteBuffer, 4194304)
	setIfZero(&cfg.Pool.Size, 3)
	setIfZero(&cfg.Pool.MaxStreams, 100)
}

func applyAggressive(cfg *Config) {
	setIfZero(&cfg.SMUX.MaxFrameSize, 65535)
	setIfZero(&cfg.SMUX.MaxReceiveBuffer, 16777216)
	setIfZero(&cfg.SMUX.MaxStreamBuffer, 8388608)
	setIfZero(&cfg.SMUX.KeepAliveInterval, 5)
	setIfZero(&cfg.SMUX.KeepAliveTimeout, 15)
	setIfZero(&cfg.Advanced.KeepAlive, 15)
	if !cfg.Advanced.NoDelay {
		cfg.Advanced.NoDelay = true
	}
	setIfZero(&cfg.Advanced.ReadBuffer, 16777216)
	setIfZero(&cfg.Advanced.WriteBuffer, 16777216)
	setIfZero(&cfg.Pool.Size, 5)
	setIfZero(&cfg.Pool.MaxStreams, 200)
}

func applyLatency(cfg *Config) {
	setIfZero(&cfg.SMUX.MaxFrameSize, 16384)
	setIfZero(&cfg.SMUX.MaxReceiveBuffer, 2097152)
	setIfZero(&cfg.SMUX.MaxStreamBuffer, 1048576)
	setIfZero(&cfg.SMUX.KeepAliveInterval, 5)
	setIfZero(&cfg.SMUX.KeepAliveTimeout, 15)
	setIfZero(&cfg.Advanced.KeepAlive, 10)
	if !cfg.Advanced.NoDelay {
		cfg.Advanced.NoDelay = true
	}
	setIfZero(&cfg.Advanced.ReadBuffer, 2097152)
	setIfZero(&cfg.Advanced.WriteBuffer, 2097152)
	setIfZero(&cfg.Pool.Size, 2)
	setIfZero(&cfg.Pool.MaxStreams, 50)
}

func applyGaming(cfg *Config) {
	setIfZero(&cfg.SMUX.MaxFrameSize, 8192)
	setIfZero(&cfg.SMUX.MaxReceiveBuffer, 1048576)
	setIfZero(&cfg.SMUX.MaxStreamBuffer, 524288)
	setIfZero(&cfg.SMUX.KeepAliveInterval, 3)
	setIfZero(&cfg.SMUX.KeepAliveTimeout, 10)
	setIfZero(&cfg.Advanced.KeepAlive, 5)
	if !cfg.Advanced.NoDelay {
		cfg.Advanced.NoDelay = true
	}
	setIfZero(&cfg.Advanced.ReadBuffer, 1048576)
	setIfZero(&cfg.Advanced.WriteBuffer, 1048576)
	setIfZero(&cfg.Pool.Size, 4)
	setIfZero(&cfg.Pool.MaxStreams, 50)
}

func setIfZero(ptr *int, val int) {
	if *ptr == 0 {
		*ptr = val
	}
}
