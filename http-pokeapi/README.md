# HTTP PokéAPI

HTTP server (port 8080) that talks to the Pokémon API through a small typed client (`internal/`). It is the fixture-backed sample from Keploy's HTTP lanes: in CI the upstream PokéAPI responses are served from a local fixture instead of the public internet (see the `http_pokeapi` script in keploy/keploy).

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/http-pokeapi
docker compose up --build   # or: go mod download && go run .
```

Self-contained under Docker (`Dockerfile`, `docker-compose.yaml` publishing 8080). The checked-in `keploy/` folder holds a previously recorded set for inspection.
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
docker compose down   # if the Run step left it up: recording must start the app itself
sudo keploy record -c "docker compose up" --container-name http-pokeapi --build-delay 30
curl http://localhost:8080/api/locations   # in another terminal, while recording (routes live under /api; / alone is a 404)
# Ctrl+C in the recording terminal to stop recording, then:
sudo keploy test -c "docker compose up" --container-name http-pokeapi --build-delay 30 --delay 10
```

Note the committed `http-pokeapi` binary in this directory is a build artifact, not source — rebuild from `main.go`/`greet.go` instead of running it.