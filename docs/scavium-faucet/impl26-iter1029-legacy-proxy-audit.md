# Implementation 26 - Iteration 1029: legacy proxy slot guard

Scope: PhaseX.7 ERC20 authority, no live chain activity.

The auto-approval guard previously inspected EIP-1967 implementation, beacon and admin storage slots, but not the ERC-1822 PROXIABLE slot or the legacy EIP-1967 rollback slot. The verified contract can expose ordinary ERC20 metadata and an owner/role result while retaining an upgrade/delegation mechanism. Such evidence is not eligible for the conservative automatic-approval policy.

The verifier now checks both additional storage slots at the same confirmed block, requires canonical 32-byte RPC storage responses and fails closed when nonzero, malformed, canceled or unavailable. Both checks run before Ownable/AccessControl authority calls. This is an incremental detection guard, not exhaustive proxy detection; unknown proxy/diamond architectures remain an acceptance gap.

Regression: `TestAuthority1029RejectsLegacyProxySlots` checks both slots and an ordinary zero-slot contract; `TestAuthority1029LegacyProxyRejectsBeforeRoleFallback` covers direct role and combined policy.

Validation: chain package five repetitions PASS, chain package race PASS. Global suite attempted but timed out; do not certify it. No EVM testing performed.
