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
sudo keploy record -c "docker compose up"
bash run_random_1000.sh   # in another terminal, while recording
sudo keploy test -c "docker compose up" --delay 10
```

Compare the deduplicated mock count in `keploy/test-set-*/mocks.yaml` against the number of requests driven.