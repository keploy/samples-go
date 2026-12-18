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
sudo keploy record -c "go run ."
bash curl.sh   # in another terminal, while recording
sudo keploy test -c "go run ." --delay 10
```

Each endpoint's replay verdict (and its risk label in the report) is the behaviour under test — change a response shape in `main.go`, re-record, and watch the classification move.