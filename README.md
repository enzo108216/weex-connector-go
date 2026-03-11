# WEEX Go Connectors

[![Open Issues](https://img.shields.io/github/issues/weex-labs/weex-connector-go)](https://github.com/weex-labs/weex-connector-go/issues)
![Go Version](https://img.shields.io/badge/Go-%3E%3D1.21-brightgreen)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Collection of modular, auto-generated Go SDKs for WEEX APIs.

## Prerequisites

Before using the SDK, ensure you have:

- Go 1.21 or later
- Go modules enabled

## Available SDK

- [weex-common](./clients/common) - Shared runtime utilities for configuration, signing, transport, errors, and WebSocket support.
- [weex-spot](./clients/spot) - Spot trading connector with REST APIs, WebSocket APIs, and WebSocket Streams.
- [weex-contract](./clients/contract) - Contract trading connector with REST APIs, WebSocket APIs, and WebSocket Streams.

## Documentation

For detailed information, refer to:

- [WEEX Spot API Documentation](https://www.weex.com/api-doc/spot)
- [WEEX Contract API Documentation](https://www.weex.com/api-doc/contract)
- [WEEX Go Common Runtime](./clients/common/README.md)
- [WEEX Go Spot SDK](./clients/spot/README.md)
- [WEEX Go Contract SDK](./clients/contract/README.md)

Repository: [weex-labs/weex-connector-go](https://github.com/weex-labs/weex-connector-go)

Connector-specific scope notes, staging guidance, and runnable examples are documented in each client README.

## Installation

Each connector is imported from this module by package path. For example:

```bash
go get github.com/weex-labs/weex-connector-go/clients/spot@latest
```

Or to add multiple connectors at once:

```bash
go get github.com/weex-labs/weex-connector-go/clients/common@latest github.com/weex-labs/weex-connector-go/clients/spot@latest github.com/weex-labs/weex-connector-go/clients/contract@latest
```

For local repository validation from the root:

```bash
go test ./...
```

## Contributing

Since this repository contains generated SDK code, we recommend you:

1. Open an issue before proposing API surface changes or reporting generator mismatches.
2. Keep shared runtime changes in [clients/common](./clients/common).
3. Update the affected README, examples, and tests together when public behavior changes.

## License

See the [LICENSE](./LICENSE) file for licensing details.
