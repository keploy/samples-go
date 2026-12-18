# Proxy Stress Test

Regression/stress app for the Keploy proxy data path: transfer endpoints (`POST /api/transfer`, `/api/post-transfer`, `/api/batch-transfer`, `GET /health`) executed against PostgreSQL through a tinyproxy + Caddy stub topology (`docker-compose.yml`, `init.sql` schema). Built to churn many concurrent proxied connections while recording and replaying.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/proxy-stress-test
docker compose up -d --build
```

Topology: the app (`proxyStressApp`) talks to `postgres:16-alpine`; `vimagick/tinyproxy` and `caddy:2-alpine` (config in `httpstub.Caddyfile`) stand in as the proxied HTTP path. `keploy.yml` in this directory carries the recorded-run settings used by CI.
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
sudo keploy record -c "docker compose up"
curl -X POST http://localhost:8080/api/transfer -d '<transfer payload>'   # see main.go for payload fields; drive repeatedly for load
sudo keploy test -c "docker compose up" --delay 10
```

Watch mock counts and replay duration as the connection count grows — this sample exists to catch proxy throughput and mock-store regressions.