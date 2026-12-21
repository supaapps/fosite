# Contributing to Supaapps Fosite

Target `release/v0.49`. Keep one fix per PR, link the public upstream change
if applicable, preserve attribution and include a regression test. Explain
any user-visible changes. [Report vulnerabilities privately](SECURITY.md).

Run the following from the repository root with a patched Go 1.26 or newer.

```sh
go generate .
go mod tidy
git diff --exit-code
go test ./...
go test -race ./...
./scripts/test-consumer.sh
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

The consumer runs in a temporary module. Supply a published revision to test
without a local replacement, for example `./scripts/test-consumer.sh v0.49.1`.
Release candidates must pass CI on the minimum and stable Go versions,
race tests on stable, dependency review and a clean consumer install.
