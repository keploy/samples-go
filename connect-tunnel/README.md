# Connect Tunnel

Minimal HTTP app for testing Keploy's HTTP CONNECT tunnel recording and replay. `GET /health` needs no external dependency; `GET /via-proxy` fetches an HTTPS URL through the HTTP_PROXY/HTTPS_PROXY CONNECT tunnel.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/connect-tunnel
go mod download && go run .
```

Traffic for recording is scripted in `curl.sh` (both endpoints). The same corner is exercised in CI by the `connect_tunnel` lane in keploy/keploy (`.github/workflows/test_workflow_scripts/golang/connect_tunnel/`).
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
# /via-proxy fetches through HTTP_PROXY/HTTPS_PROXY: point both at a
# reachable HTTP proxy first (any local proxy, e.g. tinyproxy on :3128),
# or the app will fetch directly and no CONNECT tunnel is recorded.
export HTTPS_PROXY=http://localhost:3128 HTTP_PROXY=http://localhost:3128
sudo keploy record -c "go run ."
bash curl.sh   # in another terminal, while recording
# Ctrl+C in the recording terminal to stop recording, then:
sudo keploy test -c "go run ." --delay 10
```

Replay answers the tunneled HTTPS fetch from the recording; no external network is needed once recorded.