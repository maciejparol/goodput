# Security policy

Only the latest release receives fixes.

## Reporting a vulnerability

Please do not open a public issue. Report it through
[the private form](https://github.com/maciejparol/goodput/security/advisories/new),
with the steps to reproduce it and the impact you see. You will get an answer
within 7 days.

## What Goodput stores

Every result keeps the visitor's IP address and `User-Agent` header, and the
random ID of the cookie that finds a browser's own results. Nothing is sent
anywhere else, and the page loads nothing from other servers.

## What protects it

| | |
| --- | --- |
| The password | Goodput is given only a salted hash of it: PBKDF2 with SHA-256 and 600,000 iterations. It still crosses the network when you sign in, so use HTTPS outside a network you trust. |
| Sign-in | Ten attempts in five minutes per address. Sessions last 30 days and end when the password hash changes; the database keeps only their keyed hashes. |
| Results | A browser sees and deletes only its own, unless it is signed in or `GOODPUT_PUBLIC_RESULTS` is on. |
| Other websites | Cannot change anything or open a WebSocket. |
| `X-Forwarded-For` and the sign-in header | Believed only from `GOODPUT_TRUSTED_PROXIES`. |
| The container | Has no shell and does not run as root. It works with `read_only: true` and `cap_drop: [ALL]`, as in [`compose.yaml`](compose.yaml). |
| Load | `GOODPUT_MAX_STREAMS` limits how many tests run at once. A test is meant to fill the link, so think twice before opening Goodput to the internet. |

## Verifying an image

Images are built by GitHub Actions from the tagged commit and signed:

```sh
gh attestation verify oci://ghcr.io/maciejparol/goodput:latest --repo maciejparol/goodput
```
