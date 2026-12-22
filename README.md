<div align="center">

<img src="frontend/public/icon.svg" alt="" height="80">

# Goodput

**A self-hosted speed test that shows the real upload, also behind a reverse proxy.**

[![CI](https://github.com/maciejparol/goodput/actions/workflows/ci.yml/badge.svg)](https://github.com/maciejparol/goodput/actions/workflows/ci.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/maciejparol/goodput/badge)](https://scorecard.dev/viewer/?uri=github.com/maciejparol/goodput)
[![Release](https://img.shields.io/github/v/release/maciejparol/goodput)](https://github.com/maciejparol/goodput/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

<img src="docs/images/test-en.png" alt="A test in progress: the dial shows the upload, charts show the speed and the ping so far, and earlier results are listed below" width="760">

</div>

It measures the link between a browser and your server: Wi-Fi in the
bedroom, the cable to the office, the VPN. Not your internet connection.

*Goodput* (good + throughput) is the networking term for the data that
actually arrives, without packet headers and retransmissions.

- **Real numbers.** The side that receives the data counts it, so a proxy
  cannot inflate the result. [Checked against iperf3](#accuracy).
- **Ping under load**, which shows whether a big download will spoil a call.
- **Live charts** of the speed and the ping during a test, kept with the result.
- **History** with the device, browser and IP address of every test, and CSV
  export.
- **Guests welcome.** Anyone can run a test and see their own results. You
  sign in and see everyone's.
- **Small.** One 17 MB image without a shell, a SQLite file, no other
  services.

The page is in English and Polish, and works on phones.

<img src="docs/images/history-en.png" alt="An opened result in the history, with charts of its download, upload and ping" width="640">

## Quick start

Choose a password. Goodput needs only its hash, which this prints:

```sh
docker run --rm -it ghcr.io/maciejparol/goodput:latest hash-password
```

```yaml
services:
  goodput:
    image: ghcr.io/maciejparol/goodput:latest
    restart: unless-stopped
    ports:
      - 8080:8080
    environment:
      GOODPUT_PASSWORD_HASH: pbkdf2-sha256:600000:... # The whole printed line.
    volumes:
      - data:/data

volumes:
  data:
```

Open http://localhost:8080 and press **Start**. Sign in as `admin`, with the
password and not the hash.

With a folder instead of a volume, give it to the user the container runs as:
`chown 65532:65532 ./data`.

## From a terminal

The same program can run a test without a browser: on a Raspberry Pi, from
cron, or in Home Assistant.

```sh
docker run --rm ghcr.io/maciejparol/goodput:latest test https://speed.example.com
```

```
Ping      3.1 ms
Download  612 Mbps, ping 9.4 ms
Upload    287 Mbps, ping 24 ms
```

Without Docker, download the program for your system from
[Releases](https://github.com/maciejparol/goodput/releases). It is one file
that needs nothing else, on any Linux distribution. `linux-arm` is for a
32-bit Raspberry Pi OS. Each release has checksums, an SBOM and signed build
provenance, which `gh attestation verify goodput-linux-amd64 --repo
maciejparol/goodput` checks. On macOS and Windows use the program and not Docker,
whose virtual machine can lower the result.

The result goes to the history, where you see it when signed in. To give it a
name, set the same `GOODPUT_TOKEN` on the server and where the test runs;
`openssl rand -hex 32` makes one:

```sh
GOODPUT_TOKEN=... goodput test --name office https://speed.example.com
```

`goodput --help` lists the commands and settings, and `goodput test --help`
the options of a test. `--json` prints the speeds in bits per second and the
times in milliseconds. A test that fails exits with 1.
A redirect to HTTPS is followed, but one to another host is an error.

## Behind a reverse proxy

Traefik and Caddy need nothing special. nginx has to be told to pass
WebSockets, and HAProxy to keep them off HTTP/2. Ready-made configurations,
also for signing in with Authelia or Authentik:
[docs/reverse-proxy.md](docs/reverse-proxy.md).

## Settings

| Variable | Default | |
| --- | --- | --- |
| `GOODPUT_PASSWORD_HASH` | | Hash of the one account's password, from `hash-password`. Without it nobody can sign in, and every browser sees only its own results. |
| `GOODPUT_PASSWORD_HASH_FILE` | | A file with the hash, such as a Docker secret. |
| `GOODPUT_USERNAME` | `admin` | |
| `GOODPUT_TRUSTED_PROXIES` | | Addresses and networks of your reverse proxies, separated by commas: `172.30.0.0/24,10.0.0.5`. |
| `GOODPUT_AUTH_HEADER` | | Header with the user your proxy has signed in, such as `Remote-User`. [Read this first](docs/reverse-proxy.md#signing-in-through-the-proxy). |
| `GOODPUT_TOKEN` | | Lets [tests from a terminal](#from-a-terminal) name their results. At least 20 characters. It does not let anyone see or delete results. |
| `GOODPUT_PUBLIC_RESULTS` | `false` | With `true`, **everyone sees and may delete every result**, so it cannot be combined with signing in. |
| `GOODPUT_MAX_STREAMS` | `50` | Connections for all tests together. One test uses five. |
| `GOODPUT_CHART_DAYS` | `30` | How long the chart of a test is kept. The result stays. `0` keeps charts as long as their results. |
| `GOODPUT_RESULT_DAYS` | `0` | How long results are kept, with their charts. `0` keeps them until you delete them. |
| `GOODPUT_ADDRESS` | `:8080` | |
| `GOODPUT_DATABASE` | `/data/goodput.db` | |
| `GOODPUT_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |

One address can save 30 results in five minutes, so that a guest cannot fill
the disk. Tests with the `GOODPUT_TOKEN` are not limited. Behind a proxy that
is not in `GOODPUT_TRUSTED_PROXIES`, all visitors count as one address.

A new hash signs everyone out, also one of the same password.

## Accuracy

The same link, limited to a known speed, measured with Goodput in Chromium
and with `iperf3`, in Mbps:

| Limit, down / up | iperf3 | Goodput | behind Traefik | behind nginx | behind Caddy | behind HAProxy |
| --- | --- | --- | --- | --- | --- | --- |
| 900 / 300 | 861 / 287 | 861 / 287 | 860 / 286 | 856 / 287 | 860 / 286 | 860 / 287 |
| 100 / 20 | 95.7 / 19.0 | 95.6 / 19.1 | 95.4 / 19.1 | 95.1 / 19.0 | 95.5 / 19.1 | 95.5 / 19.2 |
| 20 / 5 | 19.0 / 4.8 | 19.2 / 4.6 | 19.1 / 4.6 | 19.0 / 4.7 | 19.1 / 4.7 | 19.1 / 4.7 |

The limit includes packet headers, which is why both stay about 4% below it.
On the slowest link `iperf3` itself varies by 3% from run to run.

`mise run accuracy` repeats it on your machine.

## Why upload goes wrong elsewhere

Many browser tests upload with ordinary requests and count what the browser
has sent. A proxy may answer before it has read the request, refuse it for
its size, or buffer it. The browser then reports a speed that the network
never had.

Goodput sends over WebSockets, and the server reports what has arrived ten
times a second. The first two seconds of each direction are left out, while
TCP is still finding out how fast the link is.

## Updating and backup

```sh
docker compose pull && docker compose up --detach
```

The database is updated on start. Everything is in the `/data` volume; stop
the container before you copy it.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) explains the setup and the layout of the
code. Report vulnerabilities [privately](SECURITY.md).

[MIT](LICENSE)
