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
docker compose down   # if the Run step left it up: recording must start the stack itself
sudo keploy record -c "docker compose up" --container-name proxyStressApp --build-delay 30
# in another terminal, while recording (the endpoints take no request body):
curl http://localhost:8080/api/transfer
curl http://localhost:8080/api/batch-transfer
curl http://localhost:8080/api/post-transfer
# Ctrl+C in the recording terminal to stop recording, then:
sudo keploy test -c "docker compose up" --container-name proxyStressApp --build-delay 30 --delay 10
```

Watch mock counts and replay duration as the connection count grows — this sample exists to catch proxy throughput and mock-store regressions.