# gRPC Apps

Home for the gRPC sample applications. Most samples are single-purpose
directories at the top level of this repository (for example
[`grpc-mongo`](../grpc-mongo)); this folder collects the multi-protocol
variant:

| Sample | What it shows |
|---|---|
| [`multi-proto`](multi-proto/) | One gRPC service defined across multiple `.proto` files (with its own `README.md`, server, and vendored third-party protos). Start there. |

Each sub-sample keeps its own `README.md`, `.proto` files, and run
instructions next to its code.
