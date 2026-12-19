# HTTP XML

Single-file HTTP server (port 9090) whose `GET /xml` endpoint renders an XML document. A minimal reproduction for XML body recording, matching, and diffing — no dependencies beyond the standard library.

## Run the sample

```bash
git clone https://github.com/keploy/samples-go.git && cd samples-go/http-xml
go run main.go   # single-file sample: no go.mod, so run the file, not the package
```


## Record and replay with Keploy

Install Keploy (see the [Keploy installation docs](https://keploy.io/docs/server/installation/)), then:

```bash
sudo keploy record -c "go run main.go"
curl http://localhost:9090/xml   # in another terminal, while recording
# Ctrl+C in the recording terminal to stop recording, then:
sudo keploy test -c "go run main.go" --delay 10
```

Replay diffs the XML body field by field; whitespace/formatting differences are the interesting cases.