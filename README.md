# lightsout-demo

Throwaway sandbox repository for Lightsout Demo 0: one tiny switched feature
run end to end through the factory shape, three times, with glue logged.

A deliberately boring Go product-catalog API:

- `GET /products` — list products
- `GET /products/{id}` — one product, 404 if unknown
- Switches live in `flags/flags.flagd.json` (flagd format, default off).
  `FLAGS_FILE` overrides the path; the file is re-read per request so a
  holdout run can flip a switch without restarting.

Run it: `go run ./cmd/catalog` (listens on `:8080`, `ADDR` overrides).
Test it: `go test ./...`

Features land behind switches that default to off. The contract Verify
applies is `.factory.yaml`; CI definitions, the contract, and ownership are
protected paths.
