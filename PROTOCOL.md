# IEEE 2030.5 protocol introduction

For readers who do not know IEEE 2030.5 yet. It explains the words and the
shape of the protocol that the other documents of `go-ieee20305` assume. It
does not replace the standard.

## What it is

IEEE 2030.5 lets a utility or an aggregator talk to equipment at the
customer: inverters, batteries, EV chargers and meters, together called
distributed energy resources (DER). The server publishes limits, set-points,
prices and messages; the devices follow them and report back. It grew out of
the Smart Energy Profile 2.0 (SEP2), and IEEE publishes it.

Editions 2018 and 2023 differ in optional elements and resources. Two
**profiles** narrow the standard for real use: **CSIP** in California, where
new inverters have to support it, and **CSIP-AUS** in Australia, which adds
site limits (dynamic operating envelopes).

`go-ieee20305` implements client and server; [LIMITATIONS.md](LIMITATIONS.md)
lists what it does not do.

## Roles and data model

The **server** belongs to the utility or the aggregator. The **client** is the
device, a gateway in front of it, or an aggregator that acts for many devices.
The client always starts the conversation.

Everything is a **resource** with a path, as on a web site. A client begins at
**DeviceCapability** (`/dcap`) and follows **links** from there. It does not
build paths itself, because every server may choose its own.

| Resource | What it holds |
|---|---|
| EndDevice | one device known to the server |
| Registration | the PIN of that device |
| FunctionSetAssignments | which programs apply to the device |
| DERProgram | a program with a **primacy**; the lower number wins |
| DERControl | an event: "limit export to 5 kW from 14:00 for 30 minutes" |
| MirrorUsagePoint | readings the device posts to the server |

An event is planned ahead: the client reads it, waits for its start and
carries it out by itself. When events overlap, primacy and then creation time
decide.

## On the wire

It is REST over HTTPS with XML (`application/sep+xml`). Clients use `GET`,
`PUT`, `POST` and `DELETE`.

```text
TCP
  └─ TLS 1.2, certificates on both sides
       └─ HTTP
            └─ XML resources
```

| Layer | Role | Package |
|---|---|---|
| Certificates | device identity, chain checks | `security` |
| HTTP | client and server | `client`, `server` |
| Resources | the types of the schema | `ieee20305` (module root), `csipaus` |
| Behaviour | a device that follows its server, event planning | `agent`, `schedule` |
| Local network | finding a server with DNS-SD | `discovery` |

Lists are read in pages with `s` (start) and `l` (limit).

## A typical exchange

```mermaid
sequenceDiagram
    participant D as Device
    participant S as Utility server
    D->>S: TLS, both sides show a certificate
    D->>S: GET /dcap
    S-->>D: links to EndDeviceList, Time, ...
    D->>S: GET EndDevice and its Registration
    S-->>D: PIN: the device compares it
    D->>S: GET FunctionSetAssignments, DERProgram, DERControlList
    S-->>D: event: 5 kW limit at 14:00
    D->>S: POST Response: event received
    Note over D: 14:00, the limit applies
    D->>S: POST Response: event started
    D->>S: POST meter readings
```

- The device asks again at the server's `pollRate`, or **subscribes** to a
  resource and receives notifications at an address of its own.
- An event may ask for a **Response** when it is received, started, completed,
  cancelled or superseded.

## Terms

| Term | Meaning |
|---|---|
| DER | distributed energy resource: an inverter, a battery, a charger |
| LFDI, SFDI | the long and short device identifier, taken from the SHA-256 fingerprint of the certificate |
| PIN | a number given to the device outside the protocol, to check that this is the right server |
| Function set | a group of resources for one job: DER, pricing, metering, messaging |
| FSA | function set assignments |
| Primacy | the priority of a program; lower wins |
| Default control | what applies while no event is active |
| Randomisation | a random shift of start or duration, so that devices do not all switch at once |
| CSIP | Common Smart Inverter Profile |

## Security

Security is part of the standard. Both sides show a certificate, and the
fingerprint of the certificate is the identity of the device; there are no
passwords. The cipher suite of the standard is
`TLS_ECDHE_ECDSA_WITH_AES_128_CCM_8`, which many general TLS libraries do not
offer; here the separate module [tlsccm](tlsccm) has it. What a device may see
or change is decided by the server. [SECURITY.md](SECURITY.md) has the
settings of this library.

## What to read next

- [README.md](README.md): install, client and server
- [docs/FEATURES.md](docs/FEATURES.md): function sets and their status
- [LIMITATIONS.md](LIMITATIONS.md): what is not implemented
- [IEEE 2030.5](https://standards.ieee.org/ieee/2030.5/5897/), from IEEE
