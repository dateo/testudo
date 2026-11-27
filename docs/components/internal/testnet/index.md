# Directories

* [kerneltests](kerneltests/) - 1 concepts

# Component

* [internal/testnet/kerneltests](kerneltests.md) - Package kerneltests finds the tests that need a real kernel (network namespaces, nftables, the managed daemons), so scripts/netns-tests.sh runs every one of them and none is forgotten (docs/decisions/0027-test-architecture.md, T1 layer 5).
