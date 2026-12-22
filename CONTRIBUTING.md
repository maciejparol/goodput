# Contributing

Thanks for helping. Wrong results are the most valuable reports: please add
what `iperf3` shows between the same two machines, and the proxy in between.

Questions and ideas are best asked in
[Discussions](https://github.com/maciejparol/goodput/discussions). Everyone
taking part follows the [code of conduct](CODE_OF_CONDUCT.md).

## Setup

The tools are pinned in [`mise.toml`](mise.toml). With
[mise](https://mise.jdx.dev):

```sh
mise trust && mise install
mise run setup
```

| Task | |
| --- | --- |
| `mise run dev` | The server, and the page at http://localhost:5173 that reloads on every change. |
| `mise run check` | Everything CI checks: lint, types and tests. |
| `mise run build` | One `./goodput` with the page inside. |
| `mise run accuracy` | Compare with `iperf3` through every proxy, and the ping under load with `ping`. Needs Docker and fourteen minutes. |

## Layout

| Path | |
| --- | --- |
| `cmd/goodput/` | Start, stop, the container's health check and `hash-password`. |
| `internal/measure/` | The server's half of a test: three WebSocket streams. |
| `internal/speedtest/` | The other half when a test runs from a terminal. It measures the same way as the page, so a change to one belongs in both. The tests of both read the same `testdata/cases.json`. |
| `internal/server/` | The HTTP API and the page. |
| `internal/history/`, `internal/database/` | Results, and the SQLite file with its migrations. |
| `internal/auth/`, `internal/password/`, `internal/clientip/` | Who is signed in, the password's hash, and who is behind the proxy. |
| `frontend/src/lib/measure/` | The browser's half of a test. Each stream runs in its own worker, so drawing the page does not slow it down. |
| `frontend/src/lib/trace/` | The charts of a test. |
| `frontend/src/lib/` | The page: Svelte and TypeScript. Texts are in `i18n.ts`. |
| `e2e/` | The accuracy check, and the proxies it runs through. |

## How a test works

1. A ping goes back and forth on its own connection for the whole test. The
   2.5 seconds after the first reply, on an idle link, give the ping and the
   jitter.
2. **Download:** four connections for ten seconds. The browser counts what
   arrives.
3. **Upload:** the same, the other way. The server counts and reports back ten
   times a second.

A speed is what arrived after the first two seconds, divided by the time, and
summed over the connections. A connection that goes quiet for longer than two
seconds has stalled, and that time counts too.

The next ping leaves 25 to 75 ms after the last reply, at random. With a fixed
pause the pings fell into step with the queue on the link and kept meeting it
when it was short: some results were 15 ms too low.

The ping under load depends on how much data waits in front of the slowest
link. That differs between runs, and between the page and a terminal, also at
the same speed. So `mise run accuracy` does not expect a certain ping: it runs
`ping` during every test and compares the two.

The chart has a point for every 250 ms: what arrived in that time, and the
median ping. It is made of the same samples as the result, but shows the first
two seconds too.

## Conventions

- Code and commit messages are in English.
- No comments that explain the code, only those that tools read.
- Speeds are in bits per second and times in milliseconds, unless a name says
  otherwise.
- Every fix and new behaviour comes with a test. A change to the measurement
  also has to pass `mise run accuracy`.
- A released migration never changes. A new schema is a new file in
  `internal/database/migrations/`.
- What users notice is described in the README.
- A new dependency needs a reason that a few lines of code cannot give.

## Pull requests

1. Branch from `main` with a prefix for the kind of change: `feat/`, `fix/`,
   `docs/`, `chore/` or `breaking/`. It labels the pull request, which places
   it in the release notes and sets the next version.
2. `mise run check` passes.
3. Describe what changes for users, and how you tested it.

## Releasing

Every merge to `main` updates a draft under **Releases**, with the notes, the
next version and the binaries. Wait for the *Release draft* workflow before
publishing: a published release cannot get more files. Publishing the draft
creates the tag and publishes the image to `ghcr.io/maciejparol/goodput`.
