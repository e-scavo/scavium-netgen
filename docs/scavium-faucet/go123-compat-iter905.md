# SCAVIUM Faucet impl26 - incremental 905 - Go 1.23.2 compatibility

Base: implementation 26, incremental 904.

Changes: go directive 1.24.0 -> 1.23.2; go-ethereum 1.16.5 -> 1.15.11; x/sys 0.36.0 -> 0.35.0. go.sum is the candidate provided after the successful user-side Go 1.23.2 test.

Rollback originals: docs/backups/impl26-iter904-go124/go.mod and go.sum. Restore both together to project root to revert.

Reported user-side verification: go test ./... and go vet ./... passed with Go 1.23.2 on a temporary candidate. This incremental itself has not been independently run against the complete dependency tree here.

After applying run:

    GOTOOLCHAIN=local go version
    GOTOOLCHAIN=local go mod verify
    GOTOOLCHAIN=local go test -count=1 ./... -timeout 300s
    GOTOOLCHAIN=local go test -race -count=1 ./... -timeout 300s
    GOTOOLCHAIN=local go vet ./...

Also run the project-specific impl26 verification scripts appropriate to incremental 904. Do not deploy before checking behavior and dependency security implications of the go-ethereum downgrade.
