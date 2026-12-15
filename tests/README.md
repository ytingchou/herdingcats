# Tests

Unit/integration tests live beside the code (`internal/core/*_test.go`)
and run with `go test ./...`. They include fake Pi RPC and fake Herdr
fixtures and a mock Jira server — mock-based tests are kept separate from
real-runtime integration, which requires machines with Pi/Herdr installed
(see `.agent/STATUS.md` for live-validation status).
