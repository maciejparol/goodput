# Behind a reverse proxy

Goodput measures over WebSockets, so a proxy has two jobs: pass WebSocket
connections on, and keep the `Host` header. Traefik and Caddy do both on
their own.

Set `GOODPUT_TRUSTED_PROXIES` to the proxy's address or network. Without it,
every result carries the proxy's IP address instead of the visitor's, and all
visitors share the limit of 30 saved results in five minutes.

## Traefik

```yaml
services:
  goodput:
    image: ghcr.io/maciejparol/goodput:latest
    restart: unless-stopped
    environment:
      GOODPUT_PASSWORD_HASH: pbkdf2-sha256:600000:... # From hash-password.
      GOODPUT_TRUSTED_PROXIES: 172.30.0.0/24
    volumes:
      - data:/data
    networks: [goodput]
    labels:
      - traefik.enable=true
      - traefik.docker.network=goodput
      - traefik.http.routers.goodput.rule=Host(`speed.example.com`)
      - traefik.http.routers.goodput.entrypoints=websecure
      - traefik.http.routers.goodput.tls=true
      - traefik.http.services.goodput.loadbalancer.server.port=8080

networks:
  goodput:
    name: goodput
    ipam:
      config:
        - subnet: 172.30.0.0/24

volumes:
  data:
```

Traefik has to be in the `goodput` network as well.

A compression, buffering or WAF middleware does not affect the result: after
the connection is made, the data does not pass through middlewares.

## nginx

nginx does not pass WebSockets unless told to:

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      '';
}

server {
    listen 443 ssl;
    http2 on;
    server_name speed.example.com;

    ssl_certificate     /etc/ssl/speed.crt;
    ssl_certificate_key /etc/ssl/speed.key;

    location / {
        proxy_pass http://goodput:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

`client_max_body_size` and `proxy_request_buffering` do not matter here.

## Caddy

```caddyfile
speed.example.com {
	reverse_proxy goodput:8080
}
```

## HAProxy

```haproxy
global
    h2-workaround-bogus-websocket-clients

defaults
    mode http
    timeout connect 5s
    timeout client 1m
    timeout server 1m
    timeout tunnel 1h

frontend https
    bind :443 ssl crt /etc/ssl/speed.pem alpn h2,http/1.1
    option forwardfor
    http-request set-header X-Forwarded-Proto https
    use_backend goodput if { hdr(host) -i speed.example.com }

backend goodput
    server goodput goodput:8080
```

`h2-workaround-bogus-websocket-clients` matters, whatever its name says.
Without it HAProxy offers WebSockets over HTTP/2, and browsers put the whole
test into one connection. The speeds stay right, but the ping then waits
behind the data: on a 100 / 20 Mbps link it showed 494 ms during the upload
instead of 41. The page itself still uses HTTP/2.

## Signing in through the proxy

If the proxy already signs people in, with Authelia or Authentik for
example, Goodput can take the user from a header:

```yaml
environment:
  GOODPUT_TRUSTED_PROXIES: 172.30.0.0/24
  GOODPUT_AUTH_HEADER: Remote-User
```

With Traefik and Authelia:

```yaml
labels:
  - traefik.http.routers.goodput.middlewares=authelia
  - traefik.http.middlewares.authelia.forwardauth.address=http://authelia:9091/api/authz/forward-auth
  - traefik.http.middlewares.authelia.forwardauth.authResponseHeaders=Remote-User
```

> [!WARNING]
> The proxy must set or remove the header on **every** request to Goodput. If
> the middleware covers only some paths, anyone can send `Remote-User`
> themselves and see and delete every result.

Nobody can run a test without an account then, and neither can
`goodput test` through the proxy: give it an address that goes straight to
Goodput. To let guests test and keep the list to yourself, use
`GOODPUT_PASSWORD_HASH` instead.

## When it does not work

| What you see | Why |
| --- | --- |
| *Could not open a WebSocket* | The proxy does not pass WebSockets, or changes the `Host` header. Goodput's log says `stream refused` in the second case. |
| *Too many tests are running* | More connections than `GOODPUT_MAX_STREAMS` allows. One test uses five. |
| The ping under load is several times higher than without the proxy | The proxy carries WebSockets over HTTP/2. In [HAProxy](#haproxy) one line turns that off. |
| Every result has the same IP address | `GOODPUT_TRUSTED_PROXIES` does not contain the proxy. With Docker Desktop the address is always Docker's. |
| The page does not open after adding `GOODPUT_AUTH_HEADER` | The header needs `GOODPUT_TRUSTED_PROXIES`; the container's log says so and it does not start. |
