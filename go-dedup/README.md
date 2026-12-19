# Go Dedup (Gin)

Multi-endpoint Gin HTTP server used for Keploy deduplication testing: many overlapping GET/POST/DELETE routes (products, items, admin panel, catch-all style paths) generating large volumes of repeated, similar requests that must collapse into deduplicated mocks. `run_random_1000.sh` generates randomized load against it.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/go-dedup
docker compose up -d --build   # or: go mod download && go run .
```

This directory is self-contained for Docker-based recording (Dockerfile, docker-compose.yml, keploy.yml).
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
docker compose down   # if the Run step left it up: recording must start the app itself
sudo keploy record -c "docker compose up" --container-name dedup-go --build-delay 30
bash run_random_1000.sh   # in another terminal, while recording
# Ctrl+C in the recording terminal to stop recording, then:
sudo keploy test -c "docker compose up" --container-name dedup-go --build-delay 30 --delay 10
```

Identical repeated requests collapse during recording (record-side static dedup), so the recorded mock count in `keploy/test-set-*/mocks.yaml` should be far smaller than the 1000 requests driven — that gap is the dedup working.