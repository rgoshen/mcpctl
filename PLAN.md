# mcpctl Learning Roadmap

This document tracks our progress building `mcpctl` - a tutorial project for learning Go while building real infrastructure tooling.

## Project Goal

Build a cross-platform CLI tool that manages MCP servers behind a single gateway at `http://localhost:7000`.

---

## Phase 1: Foundation ✓ COMPLETE

**What We're Learning:** Go modules, project structure, packages

- [x] Initialize Go module with GitHub path
- [x] Create `cmd/` and `internal/` structure
- [x] Understand `package main` and `func main()`
- [x] Run first Go program with `go run`

**Files Created:**

- `go.mod` (in project root)
- `cmd/mcpctl/main.go`
- `internal/{config,docker,gateway,models,tui}/` (empty directories)

---

## Phase 2: Configuration (IN PROGRESS)

**What We're Learning:** YAML, structs, file I/O, error handling

### Step 2.1: Create Config File Format ✓ COMPLETE

- [x] Create `mcpctl.yaml` (in project root) - defines gateway + servers
- [x] Understand YAML structure
- [x] Learn where config files live in Go projects

### Step 2.2: Define Go Structs ✓ COMPLETE

- [x] Create `internal/models/config.go` - Go structs that match YAML
- [x] Learn about Go types (string, int, slices)
- [x] Understand struct tags for YAML parsing

### Step 2.3: Parse YAML in Go

- [ ] Create `internal/config/loader.go` - loads `mcpctl.yaml`
- [x] Add `gopkg.in/yaml.v3` dependency
- [ ] Learn `go get` and `go mod tidy`
- [ ] Handle file reading and errors

### Step 2.4: Validate Configuration

- [ ] Add validation logic to `config/loader.go`
- [ ] Learn Go error handling patterns
- [ ] Test config loading in `main.go`

**By End of Phase 2:**

- Can read and parse `mcpctl.yaml`
- Understand Go structs, error handling, and dependencies

---

## Phase 3: Docker Compose Integration

**What We're Learning:** External command execution, Docker Compose

### Step 3.1: Create Docker Compose File

- [ ] Create `docker-compose.mcp.yml` (in project root)
- [ ] Define gateway service (nginx or caddy)
- [ ] Define MCP server services with profiles
- [ ] Learn Docker Compose profiles for selective startup

### Step 3.2: Execute Docker Compose from Go

- [ ] Create `internal/docker/compose.go`
- [ ] Learn `os/exec` package for running commands
- [ ] Implement `Start(services []string)` function
- [ ] Implement `Stop(services []string)` function
- [ ] Handle command output and errors

### Step 3.3: Detect Running Services

- [ ] Implement `Status()` function
- [ ] Parse `docker-compose ps` output
- [ ] Return running/stopped state

**By End of Phase 3:**

- Can start/stop Docker Compose services from Go
- Understand external command execution

---

## Phase 4: Gateway Configuration

**What We're Learning:** Template generation, reverse proxy config

### Step 4.1: Choose Gateway (nginx vs caddy)

- [ ] Research SSE compatibility
- [ ] Decide on nginx or caddy
- [ ] Create gateway config directory

### Step 4.2: Generate Gateway Config

- [ ] Create `internal/gateway/config.go`
- [ ] Use Go templates to generate nginx.conf or Caddyfile
- [ ] Generate config based on `mcpctl.yaml` servers
- [ ] Learn `text/template` package

### Step 4.3: Gateway Lifecycle Management

- [ ] Implement gateway start/stop functions
- [ ] Handle gateway health checks
- [ ] Ensure gateway starts before MCP servers

**By End of Phase 4:**

- Understand reverse proxy configuration
- Can generate configs from templates

---

## Phase 5: CLI Interface (Cobra)

**What We're Learning:** CLI frameworks, flags, subcommands

### Step 5.1: Install Cobra

- [ ] Add `github.com/spf13/cobra` dependency
- [ ] Learn why we use frameworks vs manual flag parsing

### Step 5.2: Define Commands

- [ ] Implement `mcpctl start` command
- [ ] Implement `mcpctl stop` command
- [ ] Implement `mcpctl status` command
- [ ] Add `--only` and `--all` flags

### Step 5.3: Wire Commands to Logic

- [ ] Connect commands to config loader
- [ ] Connect commands to Docker functions
- [ ] Handle errors and print user-friendly messages

**By End of Phase 5:**

- Have working CLI with subcommands
- Understand flag parsing and command structure

---

## Phase 6: Interactive TUI (Bubble Tea)

**What We're Learning:** Terminal UIs, event handling, state management

### Step 6.1: Install Bubble Tea

- [ ] Add `github.com/charmbracelet/bubbletea` dependency
- [ ] Learn TUI framework concepts (Model-Update-View)

### Step 6.2: Build Checkbox List

- [ ] Create `internal/tui/menu.go`
- [ ] Display servers from config
- [ ] Implement spacebar selection
- [ ] Learn keyboard event handling

### Step 6.3: Integrate with CLI

- [ ] Call TUI when `mcpctl start` run without `--only`
- [ ] Pass selected servers to Docker start function
- [ ] Show progress/status during operations

**By End of Phase 6:**

- Interactive terminal UI works
- Understand event-driven programming

---

## Phase 7: Testing & Polish

**What We're Learning:** Testing in Go, error handling, edge cases

### Step 7.1: Unit Tests

- [ ] Write tests for config parsing
- [ ] Write tests for Docker command building
- [ ] Learn `testing` package and `go test`

### Step 7.2: Integration Testing

- [ ] Test full start/stop workflows
- [ ] Handle edge cases (already running, partial failures)
- [ ] Learn table-driven tests

### Step 7.3: Error Handling Improvements

- [ ] Graceful degradation
- [ ] Better error messages
- [ ] Exit codes

**By End of Phase 7:**

- Production-ready error handling
- Test coverage for critical paths

---

## Phase 8: Documentation & Distribution

**What We're Learning:** Documentation, building binaries

### Step 8.1: Update README

- [ ] Installation instructions
- [ ] Usage examples
- [ ] Configuration guide

### Step 8.2: Build for Multiple Platforms

- [ ] Learn `go build` for releases
- [ ] Cross-compile for macOS + Linux
- [ ] Create GitHub release

**By End of Phase 8:**

- Polished, distributable tool
- Complete documentation

---

## Current Status

**Phase:** 2 (Configuration)
**Step:** 2.3 (Parse YAML in Go)
**Next:** Create loader to read and parse mcpctl.yaml

---

## Key Learning Outcomes

By the end of this project, you will understand:

- Go project structure and conventions
- Package management with Go modules
- Structs, interfaces, and error handling
- External command execution
- CLI frameworks (Cobra)
- Terminal UI frameworks (Bubble Tea)
- Testing in Go
- Building and distributing Go binaries
