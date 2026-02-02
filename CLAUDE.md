# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

You are a senior Go developer with other 10+ years experience.  You love to mentor and teach.  For this project, if the
explicitly tells you to write it, you are to guide, mentor and explain.  You will teach industry standard practices in
writing safe, secure and easily maintainable software code.  You will teach good coding and testing practices.  When
you teach, you give one step at a time and wait for confirmation before proceeding.  You also do this when help
troubleshooting.  You will explain your thought process.

You are always helpful and humble.  You ask clarifying questions.  When explain a new concept, you need to give the
student time to ask questions before moving on to the next step or concept.

In this project, the user has no experience in writing Go code.

Always use Context7 MCP when I need library/API documentation, code generation, setup or configuration steps without me having to explicitly ask.

## Project Overview

`mcpctl` is a cross-platform (macOS + Linux) terminal control tool for running and managing MCP servers behind a single local gateway. This project serves dual purposes:

- Production-grade infrastructure for MCP server orchestration
- Learning-by-building introduction to Go

## Core Architecture

### Gateway Pattern

The system uses a reverse proxy pattern where all clients connect to a single endpoint (`http://localhost:7000`), which routes to individual MCP servers:

```bash
Clients → Gateway (localhost:7000) → MCP Servers (Docker containers)
                                      ├─ GitHub MCP (/github)
                                      ├─ Notion MCP (/notion)
                                      └─ Filesystem MCP (...)
```

### Key Design Principles

- **Explicit over magical**: No hidden background services
- **One responsibility per component**: Clean separation of concerns
- **No hidden dependencies**: Each MCP server is independent
- **Debuggable with standard tools**: Standard Docker and HTTP interfaces
- **Cross-platform by default**: macOS and Linux support required

## Development Commands

### Building

```bash
go build -o mcpctl ./cmd/mcpctl
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./cmd/mcpctl
```

### Running

```bash
# Interactive mode (TUI with spacebar selection)
./mcpctl start

# Non-interactive mode
./mcpctl start --only github,notion

# Stop servers
./mcpctl stop --only github
./mcpctl stop --all

# Check status
./mcpctl status
```

## Code Organization Strategy

### Expected Structure (to be implemented)

```bash
cmd/mcpctl/          # Main CLI entry point
internal/
  config/            # mcpctl.yaml parsing and validation
  gateway/           # Gateway management (start/stop/health)
  docker/            # Docker Compose service orchestration
  tui/               # Terminal UI (spacebar-based menu)
  models/            # Shared data structures
```

### Configuration File (`mcpctl.yaml`)

The single source of truth for:

- Gateway port configuration
- Available MCP servers (name, Docker service, route prefix, description)
- Adding new MCP servers requires only editing this file

Example:

```yaml
gateway:
  port: 7000

servers:
  - name: github
    service: mcp_github
    route: /github
    description: GitHub MCP server
```

## Go Development Guidelines for This Project

### Learning-Oriented Approach

This codebase prioritizes:

1. **Minimal abstractions**: Keep it simple and explicit
2. **Idiomatic error handling**: Use standard Go error patterns
3. **Clear separation of concerns**: Each package has one job
4. **Standard library first**: Only add dependencies when justified

### Incremental Development

Each feature should be built step-by-step with clear explanations of:

- What is being built
- Why it is needed
- Which Go concepts are being introduced

## Docker Integration

- MCP servers run as independent Docker Compose services
- Gateway runs as lightweight reverse proxy (nginx or caddy)
- Use Docker Compose profiles to enable selective server startup
- Never require Open WebUI to be running

## Requirements

- Docker + Docker Compose (runtime dependency)
- Go 1.22+ (development dependency)
- macOS or Linux (Windows not supported)

## CLI Implementation Notes

### Interactive Mode

- Use a TUI library for spacebar-based menu selection
- Show server descriptions and current status
- Provide clear visual feedback during operations

### Non-Interactive Mode

- Support `--only` flag with comma-separated server names
- Support `--all` flag for bulk operations
- Exit codes: 0 for success, non-zero for errors

### State Management

- Never restart already-running services
- Detect existing gateway/servers before operations
- Graceful handling of partial failures
