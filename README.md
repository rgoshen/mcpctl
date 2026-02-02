# mcpctl

`mcpctl` is a cross-platform (macOS + Linux) **terminal control tool** for running and managing MCP servers behind a **single local gateway**, with an interactive, tutorial-friendly CLI.

This project is intentionally designed as both:

- **Production-grade infrastructure**, and
- **A learning-by-building introduction to Go**.

---

## Why mcpctl Exists

Modern MCP setups tend to become fragile due to:

- Toolkits tightly coupled to specific UIs
- Hidden background services
- Networking hacks (`host.docker.internal`, `/etc/hosts`)
- Difficulty selectively enabling tools

`mcpctl` solves this by providing:

- One stable base URL: `http://localhost:7000`
- Explicit control over which MCP servers run
- A single CLI as the source of truth
- Independence from Open WebUI or any other client

---

## Core Principles

- **Explicit over magical**
- **One responsibility per component**
- **No hidden dependencies**
- **Debuggable with standard tools**
- **Cross-platform by default**

---

## High-Level Architecture

```bash
Clients (Open WebUI, Claude Code, Codex, etc.)
                |
                v
        http://localhost:7000
        +-------------------+
        |   MCP Gateway     |
        | (reverse proxy)  |
        +---------+---------+
                  |
        +---------+---------+---------+
        |                   |         |
        v                   v         v
   GitHub MCP          Notion MCP   Filesystem MCP
   (Docker)            (Docker)        (Docker)
```

- The gateway exposes **one port**
- Each MCP server is routed by **path prefix**
- Servers are independent and selectable

---

## What mcpctl Does

`mcpctl` is the orchestrator.

It:
- Presents a **spacebar-based TUI menu** to select MCP servers
- Starts a gateway if it is not already running
- Starts only the selected MCP servers
- Leaves already-running services untouched
- Provides clear status and error output
- Supports non-interactive, scriptable usage

---

## CLI Commands

### Interactive mode

```bash
mcpctl start
```

### Non-interactive

```bash
mcpctl start --only github,notion
```

### Stop servers

```bash
mcpctl stop --only github
mcpctl stop --all
```

### Status

```bash
mcpctl status
```

---

## Configuration

### `mcpctl.yaml`

Defines:

- Available MCP servers
- Docker Compose service names
- Gateway routing paths

Example:

```yaml
gateway:
  port: 7000

servers:
  - name: github
    service: mcp_github
    route: /github
    description: GitHub MCP server

  - name: notion
    service: mcp_notion
    route: /notion
    description: Notion MCP server
```

New MCP servers can be added by editing this file only.

---

## Docker Runtime

- MCP servers run as independent Docker services
- Gateway runs as a lightweight reverse proxy (nginx or caddy)
- Docker Compose profiles ensure services only start when selected
- Open WebUI is **never required** to be running

---

## Learning-Oriented Development

This project is intentionally built step-by-step.

Design goals for learning Go:

- Minimal abstractions
- Idiomatic error handling
- Clear separation of concerns
- Standard library first, libraries justified explicitly

The CLI is developed incrementally, with each step explaining:

- What is being built
- Why it is needed
- Which Go concepts are being introduced

---

## Requirements

- Docker + Docker Compose
- Go 1.22+
- macOS or Linux

No Python, Node.js, or Docker Desktop MCP Toolkit required.

---

## Build (when implemented)

```bash
go build -o mcpctl ./cmd/mcpctl
```

---

## Status

🚧 Under active development  
🎓 Educational, tutorial-driven implementation  
🔧 Production-minded architecture

---

## License

TBD
