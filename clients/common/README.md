# WEEX Common Types and Utilities for Go Connectors

[![Open Issues](https://img.shields.io/github/issues/weex-labs/weex-connector-go)](https://github.com/weex-labs/weex-connector-go/issues)
![Go Version](https://img.shields.io/badge/Go-%3E%3D1.21-brightgreen)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`weex-common` is a utility package for WEEX modular connectors, providing shared configuration, signing, transport, error handling, and WebSocket helpers for the Spot and Contract SDKs.

## Installation

Install the package directly from the module:

```bash
go get github.com/weex-labs/weex-connector-go/clients/common@latest
```

Repository: [weex-labs/weex-connector-go](https://github.com/weex-labs/weex-connector-go)

## Features

- Shared configuration types for REST APIs, WebSocket APIs, and WebSocket Streams.
- Reusable signing, transport, response, and error handling helpers.
- Base WebSocket runtime with reconnect and subscription replay support.

## Contributing

Contributions are welcome.

1. Open an issue before making shared runtime changes.
2. Keep reusable behavior in `clients/common`.
3. Update connector README files or tests when shared behavior changes.

## License

See the [LICENSE](../../LICENSE) file for licensing details.
