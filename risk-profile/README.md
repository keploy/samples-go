# Risk Profile

HTTP server whose endpoints manufacture specific change shapes — body field additions/removals and type changes, status-code changes, and header changes at low/medium/high risk (`/users-*-risk`, `/status-change-high-risk`, `/content-type-change-high-risk`, `/header-change-medium-risk`, `/schema-completely-changed`, …). Used to exercise Keploy's risk classification of recorded-vs-replayed differences.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/risk-profile
go mod download && go run .
```

All traffic is scripted in `curl.sh` (grouped by body, status/header, and combined changes). The `risk_profile` lane in keploy/keploy CI drives the same endpoints.
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
# stop the standalone server from the Run step first (same port), then:
sudo keploy record -c "go run ."
bash curl.sh   # in another terminal, while recording
# Ctrl+C in the recording terminal to stop recording, then change a
# response shape in main.go, and only then:
sudo keploy test -c "go run ." --delay 10
```

Each endpoint's replay verdict (and its risk label in the report) is the behaviour under test: record the baseline, stop recording, change a response shape in `main.go`, then replay — the classification moves against the recording. (Re-recording after the edit would capture the changed response as the new baseline and mask the change.)