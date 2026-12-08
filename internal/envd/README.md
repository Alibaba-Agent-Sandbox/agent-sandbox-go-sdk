# envd wire protocol

Agent Sandbox implements its own Go data client. The two `.proto` files describe the wire messages used by envd. They are adapted from [e2b-dev/infra, revision 9799dd02631fb863d225adf75459416af220cf84](https://github.com/e2b-dev/infra/tree/9799dd02631fb863d225adf75459416af220cf84/packages/envd/spec) under the [Apache License 2.0](LICENSE).

| Upstream source file | SHA-256 of upstream file |
| --- | --- |
| [process/process.proto](https://github.com/e2b-dev/infra/blob/9799dd02631fb863d225adf75459416af220cf84/packages/envd/spec/process/process.proto) | `8edd9358c7dbfcad96796b3f0ed8d14c262b8b14d6bc7d5e84d468941511b8e0` |
| [filesystem/filesystem.proto](https://github.com/e2b-dev/infra/blob/9799dd02631fb863d225adf75459416af220cf84/packages/envd/spec/filesystem/filesystem.proto) | `dccb895f282c7e415bd78027a28e69470fb0ddd5de0677222518ddb6a9b88430` |

The local copies use distinct descriptor filenames, a local `go_package`, a local protobuf package and an attribution comment. Trailing whitespace is trimmed. Message fields, field numbers and enum values retain the upstream wire contract. `client.go` explicitly selects the remote service paths. The application depends on the Go protobuf runtime and generic Connect transport.

To regenerate the Go message definitions, run from the repository root with `protoc` 31.1 and `protoc-gen-go` v1.36.11 on PATH.

```sh
protoc --go_out=. --go_opt=paths=source_relative \
  internal/envd/filesystem/agent_sandbox_filesystem.proto \
  internal/envd/process/agent_sandbox_process.proto
```
