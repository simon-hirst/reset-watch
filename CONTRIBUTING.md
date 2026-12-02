# Contributing

ResetWatch uses Go and the native Windows API, with no external Go dependencies. Keep the build portable and avoid adding dependencies without a clear reason.

1. Fork the repository and create a branch from `main`.
2. Make focused changes; use `gofmt` and run `go test ./...`.
3. For changes to a feed parser, add a small synthetic fixture or regression test. Do not make automated tests depend on live services.
4. For GUI or notification changes, test on Windows x64 and follow the [smoke-test checklist](docs/windows-smoke-test.md).
5. Open a pull request describing the change and test results.

Core polling, persistence, parsing and notification payloads live in `core.go`; the Windows interface and tray integration live in `main_windows.go`. Please respect upstream trackers' rate limits and avoid storing secrets, personal account data or ntfy topics in the repository.
