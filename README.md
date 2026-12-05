<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/tcq-protocol-logo2.png" width="700" height="auto">
</div>

# cirnet-tcq-protocol (Thread Controlled Quick)

![GitHub repo size](https://img.shields.io/github/repo-size/cirnetlab/cirnet-tcq-protocol)
[![codecov](https://codecov.io/gh/cirnetlab/cirnet-tcq-protocol/branch/master/graph/badge.svg?token=82JFV5AZZI)](https://codecov.io/gh/cirnetlab/cirnet-tcq-protocol)
[![CodSpeed](https://img.shields.io/endpoint?url=https://codspeed.io/badge.json)](https://app.codspeed.io/cirnetlab/cirnet-tcq-protocol?utm_source=badge)

TCQ is an implementation of the QUIC protocol but adds several features that allow for bandwidth optimization, processing flow optimization, CPU optimization, and data compression. ([RFC 9000](https://datatracker.ietf.org/doc/html/rfc9000), [RFC 9001](https://datatracker.ietf.org/doc/html/rfc9001), [RFC 9002](https://datatracker.ietf.org/doc/html/rfc9002)) in Go. It has support for HTTP/3 ([RFC 9114](https://datatracker.ietf.org/doc/html/rfc9114)), including QPACK ([RFC 9204](https://datatracker.ietf.org/doc/html/rfc9204)) and HTTP Datagrams ([RFC 9297](https://datatracker.ietf.org/doc/html/rfc9297)).

In addition to these base RFCs, it also implements the following RFCs:

* Unreliable Datagram Extension ([RFC 9221](https://datatracker.ietf.org/doc/html/rfc9221))
* Datagram Packetization Layer Path MTU Discovery (DPLPMTUD, [RFC 8899](https://datatracker.ietf.org/doc/html/rfc8899))
* QUIC Version 2 ([RFC 9369](https://datatracker.ietf.org/doc/html/rfc9369))
* QUIC Event Logging using qlog ([draft-ietf-quic-qlog-main-schema](https://datatracker.ietf.org/doc/draft-ietf-quic-qlog-main-schema/) and [draft-ietf-quic-qlog-quic-events](https://datatracker.ietf.org/doc/draft-ietf-quic-qlog-quic-events/))
* QUIC Stream Resets with Partial Delivery ([draft-ietf-quic-reliable-stream-reset](https://datatracker.ietf.org/doc/html/draft-ietf-quic-reliable-stream-reset-07))

Support for WebTransport over HTTP/3 ([draft-ietf-webtrans-http3](https://datatracker.ietf.org/doc/draft-ietf-webtrans-http3/)) is implemented in [webtransport-go](https://github.com/quic-go/webtransport-go).

## Release Policy

The TCQ protocol always aims to update to the latest versions.

## Benchmarks

The benchmarks use the standard Go `testing` package. Run them all with:

```sh
go test -run='^$' -bench=. ./...
```

[CodSpeed](https://app.codspeed.io/cirnetlab/cirnet-tcq-protocol) runs the same benchmarks (`.github/workflows/codspeed.yml`) on every push to `master` and on every pull request, and reports performance changes on the pull request.

## Contributing

We are always happy to welcome new contributors. If you have any questions, please feel free to reach out by opening an issue or leaving a comment [issues](https://github.com/cirnetlab/cirnet-tcq-protocol/issues).

## License

The code is licensed under the LicenseRef-CIRNETLAB-Proprietary-1.0. The logo and brand assets fall under the scope of LicenseRef-CIRNETLAB-Proprietary-1.0. See [assets/LICENSE.md](https://github.com/cirnetlab/cirnet-tcq-protocol/blob/master/LICENSE) for the full usage policy and details.