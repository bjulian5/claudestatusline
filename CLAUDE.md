# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go build -o claudestatusline    # Build
go test -v ./...                 # Test
go fmt ./...                     # Format
```

## Architecture

**Pipeline**: JSON stdin → Parse event → Calculate token usage → Output colored status line

**Key Files**:
- `statusline.go`: Composes status from `Section` structs (icon, content, color)
- `context.go`: Builds the context section from the event's `context_window.current_usage`
- `event.go`: StatusHookEvent struct matching Claude Code's JSON schema

**Token Usage**:
- Combines input + cache_creation + cache_read tokens
- Shows progress bar with 10 Unicode blocks (⛁, ⛀, ⛶)
- Colors: Green <60%, Yellow 60-80%, Red >80%
- Max context: `CLAUDE_CODE_AUTO_COMPACT_WINDOW` when set, else the event's `context_window_size`
- Does not use the event's `used_percentage`: since Claude Code 2.1.336 it counts against the auto-compact window, not `context_window_size`