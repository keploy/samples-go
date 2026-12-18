# gRPC with MongoDB

gRPC server (port 50051) backed by MongoDB, with a separate `client/` program and protobuf definitions in `proto/`. Exercises Keploy's gRPC recording/replay together with MongoDB wire mocks.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/grpc-mongo
docker compose up -d mongo   # dependency, then: go mod download && go run .
```

The directory ships its own `docker-compose.yml` (MongoDB 7), `keploy.yml`, and a `client/` program to drive RPCs during recording. Proto sources live in `proto/`.
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
sudo keploy record -c "go run ."
# run the sample client against the server while recording (see client/)
go run ./client
sudo keploy test -c "go run ." --delay 10
```

Replay serves both the gRPC responses and the MongoDB wire calls from the recording.