# RepairBot — Reverse TCP Tunnel

Allows AI agents to SSH into machines behind NAT via a reverse tunnel.

## Quick Start

```bash
make build-all
REPAIRBOT_TOKEN=mysecret ./bin/repairbot-server
REPAIRBOT_TOKEN=mysecret REPAIRBOT_SERVER=your-server-ip ./bin/repairbot-client
```

Then SSH through the tunnel:
```bash
ssh kure@server-ip -p 2222
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `REPAIRBOT_TOKEN` | Yes | — | Shared secret for client auth |
| `REPAIRBOT_SERVER` | Client only | `localhost` | Server hostname/IP |

## Architecture

```
ssh user@server -p 2222 → Server(:2222) → TUNNEL signal → Client → localhost:22
```

- **:9000** — Control channel (client registration + keep-alive)
- **:9001** — Data channel (tunnel connections)
- **:2222** — SSH proxy entry point

## Install Client on Pi

```bash
scp bin/repairbot-client-linux-arm64 kure@pi-ip:~/repairbot-client
ssh kure@pi-ip
chmod +x ~/repairbot-client
export REPAIRBOT_TOKEN=mysecret
export REPAIRBOT_SERVER=your-server-ip
nohup ./repairbot-client &
```
