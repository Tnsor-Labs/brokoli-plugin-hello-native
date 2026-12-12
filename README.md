# brokoli-plugin-hello-native

A minimal reference **native** (compiled) source plugin for
[Brokoli](https://github.com/Tnsor-Labs/brokoli). It is a single Go program that
speaks the subprocess + JSONL plugin protocol (ADR-002/003) and emits one
greeting row naming the platform it was compiled for.

It is published to the community catalog as `example-hello-native`, built once
per target platform and shipped as a single multi-payload `.bkg`; install picks
the payload matching the host:

```bash
brokoli plugins install example-hello-native --from community
```

## Build

The catalog build compiles one binary per target platform with:

```bash
CGO_ENABLED=0 go build -o "$PAYLOAD_DIR/hello-native" .
```

run once per platform with `GOOS`/`GOARCH` set. Locally:

```bash
go build -o hello-native . && ./hello-native spec
```

## License

Apache-2.0. See [LICENSE](LICENSE).
