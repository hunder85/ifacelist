# ifacelist

`ifacelist` prints the network interfaces on a host as a stable table: name, index, MTU, up state and addresses. The same data can be exported as JSON or CSV so it drops into scripts and spreadsheets without a second parsing step.

## What it does

- Reads interfaces from the Go standard library (`net.Interfaces`) and orders them by index, so repeated runs on the same host line up row for row.
- `--up-only` hides interfaces that are not administratively up.
- `--min-mtu N` drops interfaces below the given MTU, handy for spotting jumbo-frame or tunnel mismatches.
- `--format table|json|csv` picks the output; JSON is indented and CSV has a fixed header row.

## Usage

    go build -o ifacelist .
    ./ifacelist --up-only
    ./ifacelist --format json --min-mtu 1500
    ./ifacelist --format csv > interfaces.csv

Sample table:

    NAME    INDEX  MTU    UP   ADDRESSES
    lo      1      65536  yes  127.0.0.1/8,::1/128
    eth0    2      1500   yes  10.0.0.5/24,fe80::1/64

## Caveats

- Addresses are printed exactly as the OS reports them, including zone suffixes on link-local IPv6.
- The CSV export joins multiple addresses with a space inside one field; spreadsheets keep that field quoted.
- Interface flags and the MAC address only appear in JSON and CSV output, not in the table.
- Read-only tool: nothing on the host is changed.

## Tests

    go test ./...
