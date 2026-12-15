# Handoff

State: v0.1.0 vertical slice complete locally, tests/vet/cross-compile
green, smoke demo captured in TEST-RESULTS.md. Nothing has been pushed to
GitHub; no repo created; workflow prepared locally only.

Resume: read AGENTS.md, .agent/STATUS.md, .agent/NEXT.md,
docs/integration-contracts.md. Build: `go build ./cmd/herdingcats`
(Go >= 1.23, zero deps). Test: `go vet ./... && go test ./...`.
Release artifacts: `./scripts/build.sh v0.1.0` -> dist/ + SHA256SUMS.

First live-validation targets: real Pi RPC shapes, Herdr pane control,
extension registration, real SSH host, GitHub workflow run. Update
STATUS.md classifications as each is verified; never upgrade a claim
without evidence.
