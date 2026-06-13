# Aegis

> A terminal operating companion — not a chatbot.

Aegis is an AI companion that lives inside your terminal: it remembers your
conversations, learns your preferences, executes commands, automates tasks, and
helps you write and review code. Think Jarvis / Friday / Cortana, in a TUI.

Written in Go, built on Clean Architecture, designed to stay maintainable after
a year of growth: the core depends only on **interfaces**, and every
provider, tool, plugin, dashboard, and agent is a swappable adapter.

---

## Status

**Phase 1 — Foundation (complete).** CLI, configuration, structured logging,
the lifecycle/concurrency spine, and the command surface are in place and
tested. AI chat, memory, dashboard, tools, plugins, and background agents arrive
in subsequent phases (see Roadmap).

---

## Architecture

Dependencies point inward. Nothing in an inner ring imports an outer ring.

```
  cmd/aegis            composition root — wires everything together
      │
  commands · ui · dashboard · scheduler · plugins      delivery / adapters
      │
  agent · conversation · personality · tools           application / use-cases
      │
  ai (LLM interface) · memory · core/domain             interfaces + entities
      │
  config · logger · core (lifecycle) · pkg/event        infrastructure (leaf)
```

Two ideas make Aegis feel *alive* and shut down *cleanly*:

- **Event bus** (`pkg/event`) — a concurrency-safe pub/sub bus. Background
  agents publish events; the UI and other agents subscribe and react. No
  polling. Slow subscribers drop events rather than stalling the bus.
- **Supervisor** (`internal/core`) — every long-lived agent implements the
  `Runnable` contract (`Name`, `Start(ctx)`). One supervisor starts them under a
  shared context and coordinates graceful, bounded shutdown.

## Layout

```
cmd/aegis/            entry point (thin main: signals → commands → exit code)
internal/
  app/                composition root helper + signal-aware lifecycle
  commands/           Cobra command tree (version, config, run, chat, …)
  config/             typed config, Viper loader (YAML + env), validation
  core/               Runnable contract + Supervisor (lifecycle)
  core/domain/        shared entities: Message, Conversation, MemoryItem
  logger/             Logger interface + Zap adapter
  (ai, memory, conversation, personality, agent, tools, plugins,
   scheduler, dashboard, ui, system, voice, vision — later phases)
pkg/
  event/              reusable pub/sub bus
configs/aegis.yaml    documented default configuration
```

## Build & run

Requires Go 1.25+.

```sh
make build                 # -> bin/aegis
./bin/aegis version
./bin/aegis config show    # effective config: defaults < file < env
./bin/aegis run            # supervised runtime; Ctrl-C for graceful shutdown
make test                  # go test -race ./...
make check                 # vet + test
```

## Configuration

Everything is configurable; nothing is hardcoded. Precedence is
**defaults → `aegis.yaml` → environment**. Environment keys use the `AEGIS_`
prefix with underscores for nesting:

```sh
AEGIS_AI_PROVIDER=openai AEGIS_LOGGER_LEVEL=debug ./bin/aegis run
```

Config is searched in `.`, `./configs`, and `~/.aegis`, or pass `--config path`.
See [`configs/aegis.yaml`](configs/aegis.yaml) for the documented surface.

## Roadmap

| Phase | Scope |
|------:|-------|
| 1 ✅ | CLI · configuration · logging · command surface · lifecycle spine |
| 2 | LLM interface + providers · streaming chat · conversation · SQLite memory |
| 3 | Bubble Tea dashboard · widgets · themes · animations |
| 4 | Tool calling · git · filesystem · weather · sandboxed execution |
| 5 | Plugins · scheduler · system automation |
| 6 | Voice · vision · multi-agent system |

## Design rules

- Standard library first; external libraries only when they earn their place.
- Every package exposes interfaces; small, focused packages; no import cycles.
- Concurrency via goroutines + `context` + channels, with graceful shutdown.
- Dangerous actions (shell, process control, destructive FS ops) require
  confirmation and run sandboxed.

## License

MIT (to be added).
