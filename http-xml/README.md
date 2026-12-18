# HTTP XML

Single-file HTTP server (port 9090) whose `GET /xml` endpoint renders an XML document. A minimal reproduction for XML body recording, matching, and diffing — no dependencies beyond the standard library.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/http-xml
go run .
```


## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
sudo keploy record -c "go run ."
curl http://localhost:9090/xml   # in another terminal, while recording
sudo keploy test -c "go run ." --delay 10
```

Replay diffs the XML body field by field; whitespace/formatting differences are the interesting cases.