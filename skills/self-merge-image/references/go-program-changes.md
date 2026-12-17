# Changing the Go program built in the image

morning-brief (`morning-brief/`) is a Go program the image builds in its own
`golang` stage. Editing it is an allowed image change per `AGENTS.md` ("add or
fix a morning-brief section: Go file + test + defaults + a line in
`skills/morning-brief/SKILL.md`"; a new section ships `enabled: false`), and it
deploys through the normal PR → CI → merge → restart path.

## Test before you push

The runtime container has no `go` binary; the Dockerfile's build stage runs
`gofmt -l cmd internal`, `go vet ./...`, `go test ./...`, then `go build`, so a
compile or test error is a wasted CI cycle. Install the same toolchain the
Dockerfile pins (e.g. `golang:1.27` → `https://go.dev/dl/go1.27.4.linux-amd64.tar.gz`)
into the scratch dir and run the checks yourself:

```bash
export PATH=/opt/data/cache/go/bin:$PATH
export GOFLAGS=-mod=vendor GOTOOLCHAIN=local CGO_ENABLED=0
cd morning-brief
gofmt -l cmd internal   # empty = formatted
go vet ./...
go test ./...
```

## Replay fixtures are keyed by request order

`internal/brief/record_fs.go` names each recorded HTTP exchange
`http_<section>_<METHOD>_<path>_<shortHash(body)>` and numbers repeats of the
same method+path `_2`, `_3`, … An HTTP call added anywhere but last renumbers
every later request, so the replay serves the wrong answer and
`TestFullReplayGolden` fails with `replay … not recorded` or a diff. Add the
new request after the existing ones and append its fixture; do not renumber the
existing files.

The fixture filename is the sanitized name plus `-` and the first 10 hex chars
of `sha256(name + "\0")`, then `.json`. For a GET the body is empty, so
`shortHash` is constant across all GETs at one path. Content is a
`recordedHTTP`: `{"method","path","status","header","body"}`, where `body`
is the stringified API answer (e.g.
`{"incomplete_results":false,"items":[],"total_count":0}` for "no results").
A fresh unit test that exercises the new branch is the real coverage; the
replay fixture only has to keep the golden run whole.

If the new fixture returns items, the golden output changes — regenerate with
`go test ./cmd/morning-brief -run TestFullReplayGolden -update` and review the
diff; if it returns nothing, `testdata/golden/full.txt` must stay byte-identical.

## Validate the query against the live API

Search qualifiers are easy to get subtly wrong. Check the real response before
writing the filter: `gh api -X GET search/issues -f q='…'` (plain `-f` makes a
POST and 404s). Confirm both inclusion and exclusion cases — e.g. that an issue
the owner has commented on leaves the `-commenter:<owner>` result set.
