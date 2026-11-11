# Phase 2 Checklist - Desktop Offline Foundation

## Local Data Foundation
- [x] local student store scaffolded (desktop local-first)
- [x] outbox event model scaffolded
- [x] sync checkpoint model scaffolded
- [x] conflict model scaffolded

## Sync Engine Foundation
- [x] dry-run sync cycle implementation
- [x] standalone blocked-mode handling
- [x] outbox status transition handling (pending, synced, failed)
- [x] checkpoint update hook after sync cycle

## Desktop Diagnostics UI
- [x] offline workflow control panel
- [x] local students diagnostics table
- [x] outbox diagnostics table
- [x] sync run summary state

## Next Phase 2 Steps
- [x] wire SQLite-backed persistence (replace localStorage adapter)
- [x] implement backend push endpoint for outbox events
- [x] implement pull change feed with per-stream checkpoints
- [x] add conflict center with manual resolve actions
- [x] add integration tests for offline -> online recovery
