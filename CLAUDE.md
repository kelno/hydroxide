# hydroxide (kelno's fork)

This fork is AI-managed by its owner, kelno, under kelno's own rules, which don't apply to anyone else's agents.

Upstream is https://codeberg.org/emersion/hydroxide (remote `upstream`); the GitHub repo this fork was created from is archived.

## Build and checks

Tests are in `imap` (the UIDPLUS extension, against a real go-imap server), `imap/database` and `protonmail`. Go may not be installed on the machine you work from; the Dockerfile's build stage (`golang:latest`) is a way to build, vet and test: `go vet ./... && go test ./... && go build ./...`, with `GOFLAGS=-buildvcs=false` when the source is mounted into a container. `go vet` already reports unkeyed struct literals in `exports/messages.go`, upstream code.

When a change adds or ends a difference from upstream, update the list of them at the top of `README.md`.
