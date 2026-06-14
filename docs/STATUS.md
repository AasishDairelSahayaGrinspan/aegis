# Aegis — Build Status Log

A terminal operating companion written in Go. This file is the running ledger of
what exists, what works, and what comes next. Updated per build phase.

---

## Snapshot — Phase 1 complete

| | |
|---|---|
| **Date** | 2026-06-14 |
| **Module** | `github.com/vengeance/aegis` |
| **Go** | 1.26.4 (floor: 1.25) |
| **Lines of Go** | ~1,865 |
| **Build** | `go build ./...` → clean |
| **Tests** | `config`, `core`, `pkg/event` green; rest have no tests yet |
| **Roadmap phase** | 1 of 6 (CLI · Configuration · Logging · Commands) |

---

## What has been built

### Architectural spine (the part that has to survive a year)
- **Clean Architecture, dependency rule enforced inward.** Core depends on
  interfaces only; implementations are adapters wired in `cmd/aegis`.
- **`internal/core` — lifecycle supervisor.** A `Runnable{ Start(ctx); Stop() }`
  contract with a supervisor that starts/stops background agents, fans out a
  single root context, and performs ordered graceful shutdown. Unit-tested.
- **`pkg/event` — in-process event bus.** Pub/sub backbone so background agents
  can push to the UI instead of the UI polling. This is what will make the app
  feel "alive." Unit-tested.
- **`internal/core/domain` — domain entities.** Pure types, zero external deps.

### Phase 1 deliverables
- **`internal/config`** — typed config struct, Viper + YAML loading, validation,
  sane defaults. Everything configurable, nothing hardcoded. Tested.
- **`internal/logger`** — `Logger` interface backed by Zap; structured, leveled,
  configurable. Swappable via interface.
- **`internal/commands`** — Cobra command tree: `root`, `version`, `config`,
  `run`, `chat` (scaffold). Wired through dependency injection, not globals.
- **`internal/app`** — composition root: builds config → logger → supervisor,
  owns startup/shutdown.
- **`cmd/aegis/main.go`** — thin entrypoint; signal handling → root context.
- **`configs/aegis.yaml`** — default configuration file.
- **`Makefile`**, **`.gitignore`**, **`README.md`** — build tooling & docs.

---

## Verified
- `go build ./...` compiles with no errors.
- `go test ./...` — all packages with tests pass (config, core, event).
- Binary builds to `bin/aegis`.

---

## Not yet started (next phases)
- **Phase 2** — AI chat, streaming, conversation, memory (SQLite).
  - `internal/ai` LLM interface + provider adapters (OpenAI, Claude, Gemini,
    Groq, DeepSeek, Mistral, Ollama, LM Studio, llama.cpp).
  - `internal/memory`, `internal/conversation`, `internal/personality`.
- **Phase 3** — Bubble Tea dashboard, animations, widgets.
- **Phase 4** — Tool calling (filesystem, git, weather, …).
- **Phase 5** — Plugins, scheduler, automation.
- **Phase 6** — Voice, vision, multi-agent system.

---

## How to run
```bash
make build        # or: go build -o bin/aegis ./cmd/aegis
./bin/aegis --help
./bin/aegis version
```
