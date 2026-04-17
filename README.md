# ottermq-mcp

`ottermq-mcp` is a Go-based Model Context Protocol (MCP) server for managing an OtterMQ broker over its HTTP management API.

It runs over stdio and exposes broker operations as MCP tools, making it easy to inspect and administer OtterMQ from MCP-compatible clients.

## What It Does

This server logs into OtterMQ using a username and password, then provides MCP tools for:

- Broker overview and health checks
- Queues and message inspection
- Exchanges and message publishing
- Bindings
- Connections and consumers
- Virtual hosts
- Users

## Requirements

- Go 1.23+
- A reachable OtterMQ instance
- Valid OtterMQ credentials

By default, the server expects OtterMQ to be available at `http://localhost:3000`.

## Configuration

The server is configured with environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `OTTERMQ_URL` | `http://localhost:3000` | Base URL for the OtterMQ web service |
| `OTTERMQ_USERNAME` | `guest` | Username used to authenticate |
| `OTTERMQ_PASSWORD` | `guest` | Password used to authenticate |

The server authenticates on startup. If login fails, the process exits with an error.

## Build

Build and install the binary into your Go bin directory:

```bash
make install
```

This compiles the binary and copies it to `$(go env GOPATH)/bin/ottermq-mcp`. If you only want the binary locally without installing:

```bash
make build
# output: bin/ottermq-mcp
```

You can also run it directly without building:

```bash
OTTERMQ_URL=http://localhost:3003 go run .
```

## MCP Client Setup

This server communicates over stdio and should be configured as a local MCP server in your client.

### Claude Code

Add the server to `~/.claude.json` under the `projects` key for the repository you want it available in:

```json
{
  "projects": {
    "/path/to/your/project": {
      "mcpServers": {
        "ottermq": {
          "command": "ottermq-mcp",
          "env": {
            "OTTERMQ_URL": "http://localhost:3000",
            "OTTERMQ_USERNAME": "guest",
            "OTTERMQ_PASSWORD": "guest"
          }
        }
      }
    }
  }
}
```

This requires `ottermq-mcp` to be on your `PATH` (i.e. installed via `make install`). If it is not on your `PATH`, use the full binary path instead.

### Other MCP clients

Most clients accept an `mcpServers` block directly in their config file:

```json
{
  "mcpServers": {
    "ottermq": {
      "command": "ottermq-mcp",
      "env": {
        "OTTERMQ_URL": "http://localhost:3000",
        "OTTERMQ_USERNAME": "guest",
        "OTTERMQ_PASSWORD": "guest"
      }
    }
  }
}
```

## Exposed Tools

The server currently registers these MCP tools:

- `get_overview`
- `check_health`
- `list_queues`
- `get_queue`
- `create_queue`
- `delete_queue`
- `purge_queue`
- `get_messages`
- `list_exchanges`
- `get_exchange`
- `create_exchange`
- `delete_exchange`
- `publish_message`
- `list_bindings`
- `create_binding`
- `delete_binding`
- `list_connections`
- `close_connection`
- `list_consumers`
- `list_vhosts`
- `create_vhost`
- `delete_vhost`
- `list_users`
- `create_user`
- `delete_user`

Most read operations return formatted JSON from the OtterMQ API. Mutating operations return either formatted API responses or a short success message.

## Development

Run tests:

```bash
make test
```

Run linting:

```bash
make lint
```

Clean the build output:

```bash
make clean
```

## Project Layout

```text
.
├── main.go
├── makefile
├── go.mod
├── README.md
└── internal/ottermq
    ├── client.go
    └── handler.go
```

## Notes

- The server targets OtterMQ's HTTP API under the `/api` path.
- Queue and exchange names are URL-escaped before requests are sent.
- `get_messages` is non-destructive by default and requeues messages unless `ack_mode` is enabled.
