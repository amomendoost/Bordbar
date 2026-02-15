# BordBar

**BordBar** (Persian: بُردبار — "the patient, the enduring") is an open-source encrypted reverse tunnel written in Go, designed to bypass deep packet inspection (DPI) and internet censorship. No license servers, no expiration, no restrictions.

Single binary. ~6MB. Battle-tested against real-world censorship.

## Why BordBar?

In censored networks (Iran, China, Russia, etc.), direct VPN connections are detected and blocked by DPI firewalls within seconds. BordBar solves this by:

1. **Wrapping traffic in TLS** on port 443 — looks identical to normal HTTPS
2. **Using WebSocket framing** — indistinguishable from regular web traffic
3. **Encrypting all payload** with AES-256-GCM — DPI cannot inspect content
4. **Multiplexing streams** over persistent connections — no repeated handshakes

The result: stable tunnel connections that survive for **hours** instead of being killed in seconds.

## Features

- **DPI-Resistant Transports** — `wssmux` (WebSocket + TLS) defeats censorship firewalls
- **AES-256-GCM Encryption** — All traffic encrypted with HKDF-SHA256 derived keys
- **PSK Authentication** — HMAC-SHA256 handshake with timestamp verification
- **SMUX Multiplexing** — Hundreds of streams over a single connection
- **Connection Pooling** — Multiple persistent tunnels with automatic reconnect
- **Port Mapping** — Map multiple local ports through a single tunnel
- **Traffic Obfuscation** — Optional random padding + timing jitter
- **Performance Profiles** — `balanced`, `aggressive`, `latency`, `gaming` presets
- **Simple YAML Config** — Clean, readable configuration format

## Architecture

```
              RELAY SERVER (e.g. Iran)                    EXIT SERVER (e.g. abroad)
           ┌─────────────────────────┐                 ┌─────────────────────────┐
           │      BordBar Server     │                 │      BordBar Client     │
           │                         │   TLS Tunnel    │                         │
Users ───► │ :8553 ──► PortMapper ───┼────────────────►│ StreamHandler ──► :2096 ├──► Xray/V2Ray
           │                         │  (port 443)     │                         │       │
           │  PSK Auth               │  WebSocket +    │  PSK Auth               │       ▼
           │  AES-256-GCM            │  SMUX Mux       │  AES-256-GCM            │   Internet
           └─────────────────────────┘                 └─────────────────────────┘
```

**Protocol stack (per connection):**
```
TCP → TLS 1.3 → WebSocket → PSK Auth → AES-256-GCM → Obfuscation (opt.) → SMUX → Streams
```

## Quick Start

### 1. Build

Requires Go 1.21+.

```bash
git clone https://github.com/bordbar/bordbar.git
cd bordbar
make build              # Current platform
make linux-amd64        # Linux servers (most common)
make all                # All platforms
```

### 2. Generate TLS Certificate (on the relay server)

```bash
mkdir -p /etc/bordbar
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout /etc/bordbar/server.key \
  -out /etc/bordbar/server.crt \
  -days 3650 \
  -subj "/CN=cdn.cloudflare.com"
```

### 3. Configure

**Server** (the relay node — e.g. Iran, where users connect):

```yaml
# /etc/bordbar/server.yaml
mode: server
tunnel: "0.0.0.0:443"
transport: wssmux
psk: "your-secret-key-here"

paths:
  - /ws
  - /cdn-cgi/connect

tls:
  cert_file: /etc/bordbar/server.crt
  key_file: /etc/bordbar/server.key

maps:
  - listen: "0.0.0.0:8553"
    target: "127.0.0.1:2096"
```

**Client** (the exit node — e.g. abroad, where Xray/V2Ray runs):

```yaml
# /etc/bordbar/client.yaml
mode: client
remote: "RELAY-SERVER-IP:443"
target: "127.0.0.1:2096"
transport: wssmux
psk: "your-secret-key-here"

paths:
  - /ws
  - /cdn-cgi/connect

tls:
  sni: cdn.cloudflare.com
  insecure: true

pool:
  size: 3
```

### 4. Run

```bash
# On the relay server
./bordbar -c server.yaml

# On the exit server
./bordbar -c client.yaml
```

Users connect to `relay-server:8553` and traffic flows through the encrypted TLS tunnel to Xray on the exit server.

## Deployment Guide

### Upload Binary

```bash
scp bordbar-linux-amd64 root@your-server:/usr/local/bin/bordbar
ssh root@your-server "chmod +x /usr/local/bin/bordbar"
```

### Systemd Service

Create on both servers:

```bash
cat > /etc/systemd/system/bordbar.service << 'EOF'
[Unit]
Description=BordBar Tunnel
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/bordbar -c /etc/bordbar/server.yaml
Restart=always
RestartSec=5
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable bordbar
systemctl start bordbar
```

### Firewall

```bash
# Relay server:
ufw allow 443/tcp    # Tunnel (TLS)
ufw allow 8553/tcp   # User-facing port

# Exit server: no ports need to be opened (outbound only)
```

### Verify

```bash
# Check status
systemctl status bordbar

# Watch logs
journalctl -u bordbar -f

# Check connections
ss -tnp | grep bordbar
```

## Transport Comparison

| Transport | Protocol | DPI Resistance | Use Case |
|-----------|----------|---------------|----------|
| `tcpmux` | Plain TCP | None — blocked in seconds | Uncensored networks only |
| `wsmux` | WebSocket | Low — no encryption | HTTP-proxy environments |
| **`wssmux`** | **WebSocket + TLS** | **High — defeats DPI** | **Censored networks (recommended)** |

> **Important:** In censored networks (Iran, China, etc.), you **must** use `wssmux`. Plain TCP and unencrypted WebSocket connections are fingerprinted and killed by DPI firewalls within 30 seconds. TLS on port 443 makes the traffic indistinguishable from normal HTTPS.

## Configuration Reference

```yaml
mode: server                  # "server" or "client"
profile: balanced             # "balanced", "aggressive", "latency", "gaming"

# --- Server fields ---
tunnel: "0.0.0.0:443"        # Tunnel listener (clients connect here)
maps:                          # Port mappings
  - listen: "0.0.0.0:8553"
    target: "127.0.0.1:2096"
  - listen: "0.0.0.0:8554"
    target: "127.0.0.1:2097"

# --- Client fields ---
remote: "server-ip:443"       # Server tunnel address
target: "127.0.0.1:2096"      # Default target for forwarding

# --- Common fields ---
transport: wssmux              # "tcpmux", "wsmux", "wssmux"
psk: "your-secret-key"        # Pre-shared key (must match both sides)
no_encrypt: false              # Disable AES encryption (testing only)

# WebSocket paths (wsmux/wssmux)
paths:
  - /ws
  - /cdn-cgi/connect

# TLS (wssmux only)
tls:
  cert_file: /path/to/cert.pem    # Server: TLS certificate
  key_file: /path/to/key.pem      # Server: TLS private key
  sni: cdn.cloudflare.com         # Client: TLS SNI hostname
  insecure: true                   # Client: skip cert verification

# Connection pool (client only)
pool:
  size: 3                     # Persistent tunnel connections
  max_streams: 200            # Max streams per connection

# SMUX multiplexer tuning
smux:
  version: 1                  # Protocol version (1 or 2)
  max_frame_size: 32768       # Max frame size (bytes)
  max_receive_buffer: 4194304 # Receive buffer per session
  max_stream_buffer: 2097152  # Buffer per stream
  keepalive_interval: 10      # Keepalive ping interval (seconds)
  keepalive_timeout: 30       # Keepalive timeout (seconds)

# TCP tuning
advanced:
  keepalive: 30               # TCP keepalive (seconds)
  nodelay: true               # TCP_NODELAY (disable Nagle)
  read_buffer: 4194304        # Socket read buffer
  write_buffer: 4194304       # Socket write buffer

# Traffic obfuscation (optional)
obfuscation:
  enabled: false
  min_padding: 32             # Min random padding (bytes)
  max_padding: 256            # Max random padding (bytes)
  timing_min: 0               # Min write delay (microseconds)
  timing_max: 0               # Max write delay (microseconds)

# Logging
logging:
  level: info                 # "debug", "info", "warn", "error"
```

### Performance Profiles

| Profile | Best For | Frame Size | Buffers | Pool | NoDelay |
|---------|----------|-----------|---------|------|---------|
| `balanced` | General use | 32 KB | 4 MB | 3 | No |
| `aggressive` | Max throughput | 64 KB | 16 MB | 5 | Yes |
| `latency` | Low latency | 16 KB | 2 MB | 2 | Yes |
| `gaming` | Real-time apps | 8 KB | 1 MB | 4 | Yes |

Profile values are defaults — any explicit config value overrides the profile.

## Security

### Authentication

```
Client → Server: [32-byte HMAC-SHA256(timestamp, key)] [8-byte timestamp]
Server → Client: [0x01 = OK] or connection closed
```

- Key derived from PSK via HKDF-SHA256
- Timestamps verified with 120-second skew tolerance
- Failed auth = immediate connection close

### Encryption

All tunnel traffic is encrypted with AES-256-GCM:

```
Key = HKDF-SHA256(psk, salt="bordbar-v1-salt", info="bordbar-v1-key")
```

Frame format:
```
[2-byte length] [12-byte nonce] [ciphertext + 16-byte GCM tag]
```

### Obfuscation (Optional)

When enabled, data frames are wrapped with random padding:

```
[1-byte flags] [2-byte pad_len] [random padding] [2-byte data_len] [data]
```

### TLS Layer (wssmux)

The entire connection is wrapped in TLS 1.3, making all internal protocol details invisible to network observers. The TLS handshake SNI can be set to any domain (e.g. `cdn.cloudflare.com`) for additional camouflage.

## Troubleshooting

| Problem | Cause | Fix |
|---------|-------|-----|
| Sessions die every 30-60s | DPI blocking `tcpmux` | Switch to `wssmux` transport |
| `auth failed` | PSK mismatch | Same `psk` on both sides |
| `no active sessions` | Client not connected | Check client logs and network |
| `timestamp skew` | Clock difference > 120s | Sync with NTP: `ntpdate pool.ntp.org` |
| `connection refused` | Port not open | Open tunnel port in firewall |
| `TLS handshake error` | Wrong cert/key path | Verify `tls.cert_file` and `tls.key_file` |
| `bind: address already in use` | Port already taken | Check `ss -tlnp \| grep PORT` |

```bash
# Debug commands
journalctl -u bordbar -f              # Live logs
journalctl -u bordbar --since "5m ago" # Recent logs
ss -tnp | grep bordbar                 # Active connections
systemctl restart bordbar              # Restart service
```

## Project Structure

```
bordbar/
├── main.go                        # Entry point, flag parsing
├── Makefile                       # Build targets
├── configs/                       # Example configurations
│   ├── server-example.yaml
│   └── client-example.yaml
└── internal/
    ├── config/                    # YAML config, profiles, validation
    │   ├── config.go
    │   ├── profiles.go
    │   └── validate.go
    ├── server/                    # Server, session manager, port mapping
    │   ├── server.go
    │   ├── session.go
    │   └── portmap.go
    ├── client/                    # Client, connection pool, stream handler
    │   ├── client.go
    │   ├── pool.go
    │   └── dialer.go
    ├── transport/                 # Pluggable transports
    │   ├── transport.go           # Interface + factory
    │   ├── tcp.go                 # tcpmux (plain TCP)
    │   ├── websocket.go           # wsmux (WebSocket)
    │   └── wss.go                 # wssmux (WebSocket + TLS)
    ├── crypto/                    # Authentication + encryption
    │   ├── psk.go                 # HKDF key derivation, HMAC auth
    │   └── conn.go                # AES-256-GCM net.Conn wrapper
    ├── obfuscation/               # Traffic obfuscation
    │   └── conn.go                # Padding + timing jitter
    └── utils/                     # Shared utilities
        ├── logger.go              # Leveled logging
        ├── netutil.go             # TCP socket options
        ├── backoff.go             # Exponential backoff
        └── copy.go                # Bidirectional stream copy
```

## Building from Source

```bash
# Requirements: Go 1.21+
git clone https://github.com/bordbar/bordbar.git
cd bordbar

# Build
go build -ldflags "-s -w" -o bordbar .

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bordbar-linux-amd64 .

# Check binary size
ls -lh bordbar    # ~6 MB
```

## License

MIT — use it however you want.
