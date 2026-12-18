# DNS Dedup

Test app for Keploy DNS mock deduplication: it repeatedly resolves the same domains (`GET /resolve`, `GET /resolve-many`, plus `GET /health`) where answers rotate across IPs (round-robin / load-balancing, as with AWS services such as SQS). Keploy must deduplicate the DNS mocks per domain instead of recording a new mock for every distinct IP set.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/dns-dedup
go mod download && go run .
```

Traffic is scripted in `curl.sh`; check the recorded `mocks.yaml` to see one deduplicated DNS mock per domain rather than one per answer.
## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
sudo keploy record -c "go run ."
bash curl.sh   # in another terminal, while recording
sudo keploy test -c "go run ." --delay 10
```

On replay the rotating answers are served from the deduplicated recording.