# PhaseX impl26 — matriz de aceptación transversal (iter1227–1229)

**Base:** 46 requisitos heredados del inventario de auditoría impl25, sin sustituir ni extrapolar sus afirmaciones históricas. Esta matriz es un inventario de trazabilidad, no un certificado de 46 requisitos cerrados en impl26.

**Ejecución nueva:** `scripts/verify-impl26-iter1229.sh` prueba cuatro paquetes (`admin`, `chain`, `faucet`, `httpapi`) mediante `go test -json`; exige un único `run` y `pass` por prueba, cero `skip` y cuatro resultados de paquete exitosos. Añade pruebas de integración SQLite con repetición y `-race` focalizado. Los resultados concretos están en el log del verificador, no se deducen del inventario histórico.

**Interpretación:** `HISTÓRICO` significa PASS en la auditoría impl25; `PENDIENTE` significa que no se ha producido una atestación individual nueva para ese requisito en impl26. No se atribuye una prueba a un requisito por mera coincidencia de nombres.

| Fase | Req | Contrato | Auditoría impl25 | Evidencia histórica | Certificación individual impl26 |
|---|---|---|---|---|---|
| PhaseX.1 | PX1.1 | PhaseX roadmap defined | PASS | docs/scavium-faucet/phasex-extensions-roadmap.md (50 lines) | PENDIENTE |
| PhaseX.1 | PX1.2 | X.1-X.7 scopes documented | PASS | docs/scavium-faucet/phasex-extensions-roadmap.md lines 30-180 | PENDIENTE |
| PhaseX.1 | PX1.3 | No runtime behavior changes | PASS | Code review: zero runtime changes in X.1 | PENDIENTE |
| PhaseX.1 | PX1.4 | Phase 30 backward compatible | PASS | Claims with omitted token_id still work (test: PhasexRegistrationParityTest) | PENDIENTE |
| PhaseX.2 | PX2.1 | Bearer token auth required | PASS | cmd/scavium-faucet/internal/httpapi/handler.go:200-220 | PENDIENTE |
| PhaseX.2 | PX2.2 | HTTP status codes correct | PASS | internal/httpapi tests verify 401, 403, 404, 200 | PENDIENTE |
| PhaseX.2 | PX2.3 | No secret editing | PASS | Frontend serves \`/admin/\` without embed secrets (Phase 30 baseline) | PENDIENTE |
| PhaseX.3 | PX3.1 | SQLite schema for tokens | PASS | migrations/010_phasex_dynamic_tokens.sql creates faucet_tokens, token_registrations | PENDIENTE |
| PhaseX.3 | PX3.2 | Admin CRUD APIs | PASS | admin/admin.go: CreateDynamicToken, UpdateToken, DisableToken, ListTokens | PENDIENTE |
| PhaseX.3 | PX3.3 | Config precedence | PASS | config/config.go: TOKENS_JSON parsed, config-defined tokens override dynamic | PENDIENTE |
| PhaseX.3 | PX3.4 | Public catalog reflects state | PASS | /api/v1/tokens endpoint includes enabled dynamic tokens | PENDIENTE |
| PhaseX.3 | PX3.5 | Disabled tokens rejected | PASS | faucet/persistent_service.go:ValidateTokenClaim checks enabled flag | PENDIENTE |
| PhaseX.3 | PX3.6 | Audit trail recorded | PASS | admin_audit_logs table entries for token mutations | PENDIENTE |
| PhaseX.4 | PX4.1 | Public registration endpoint | PASS | httpapi/handler.go:165 POST /api/v1/wallet/tokens/register | PENDIENTE |
| PhaseX.4 | PX4.2 | Wallet proof required | PASS | faucet/wallet.go: verifyWalletSignature validates signature | PENDIENTE |
| PhaseX.4 | PX4.3 | Pending/approved/rejected states | PASS | domain/interfaces.go: TokenRegistrationStatus enum + Pending, Approved, Rejected constants | PENDIENTE |
| PhaseX.4 | PX4.4 | Admin review path | PASS | admin/admin.go: ReviewTokenRegistration (approve/reject with reason) | PENDIENTE |
| PhaseX.4 | PX4.5 | Durable audit trail | PASS | admin_audit_logs table: token_registration_submit, token_registration_review | PENDIENTE |
| PhaseX.4 | PX4.6 | Challenge expiry/single-use | PASS | faucet/wallet.go: ConsumeWalletChallenge, 5-minute TTL | PENDIENTE |
| PhaseX.5 | PX5.1 | Owner campaign APIs | PASS | httpapi/handler.go:166 POST /api/v1/wallet/campaigns | PENDIENTE |
| PhaseX.5 | PX5.2 | Owner proof via challenge | PASS | faucet/wallet.go verifies wallet signature | PENDIENTE |
| PhaseX.5 | PX5.3 | Ownership enforcement | PASS | admin/admin.go: UpdateCampaign validates owner_address == signer | PENDIENTE |
| PhaseX.5 | PX5.4 | Durable audit | PASS | admin_audit_logs: campaign_create, campaign_update, campaign_disable | PENDIENTE |
| PhaseX.5 | PX5.5 | Transactional semantics | PASS | store/sqlite/store.go: atomic campaign+budget+audit | PENDIENTE |
| PhaseX.6 | PX6.1 | All prior phases tested | PASS | 200+ tests across all packages | PENDIENTE |
| PhaseX.6 | PX6.2 | HTTP semantics validated | PASS | httpapi tests: 200, 201, 400, 401, 403, 404, 409, 500 | PENDIENTE |
| PhaseX.6 | PX6.3 | SQLite/in-memory parity | PASS | Tests run against both Store implementations | PENDIENTE |
| PhaseX.6 | PX6.4 | Rollback/audit injection tested | PASS | store/sqlite tests: CreateVerifiedTokenRegistration rollback on stale evidence | PENDIENTE |
| PhaseX.7 | PX7.1 | Trusted RPC config | PASS | config/config.go: SCAVIUM_FAUCET_RPC_URL (required, validated at startup) | PENDIENTE |
| PhaseX.7 | PX7.2 | Chain ID verification | PASS | chain/token_authority.go:25-30 verifies actual==configured | PENDIENTE |
| PhaseX.7 | PX7.3 | owner() call via eth_call | PASS | chain/token_authority.go:100-135 VerifyERC20Owner calls contract | PENDIENTE |
| PhaseX.7 | PX7.4 | ERC20 metadata validation | PASS | chain/token_authority.go:195-210 validates name, symbol, decimals (canonical uint256) | PENDIENTE |
| PhaseX.7 | PX7.5 | Proxy detection (fail-closed) | PASS | chain/token_authority.go:168-180 checks EIP-1967 slots + EIP-1167 | PENDIENTE |
| PhaseX.7 | PX7.6 | AccessControl role support | PASS | chain/token_authority.go:250-310 VerifyERC20Role + ERC-165 checks | PENDIENTE |
| PhaseX.7 | PX7.7 | No EIP-1271/deployer auto-approve | PASS | Explicitly unsupported (fail-closed to manual review) | PENDIENTE |
| PhaseX.7 | PX7.8 | Default role rejection | PASS | chain/token_authority.go:251 rejects zero-hash role | PENDIENTE |
| PhaseX.7 | PX7.9 | Atomic registration+token+audit | PASS | store/sqlite/store.go:2578-2640 CreateVerifiedTokenRegistration transaction | PENDIENTE |
| PhaseX.7 | PX7.10 | Evidence persisted | PASS | admin_audit_logs: token_registration_auto_approved detail includes chain, block, contract, mechanism | PENDIENTE |
| PhaseX.7 | PX7.11 | TOCTOU prevention | PASS | Evidence timestamp stale-checked 3x (before, during lock, before commit) | PENDIENTE |
| PhaseX.7 | PX7.12 | RPC outage handling | PASS | Fail-closed: errors return manual review, no claim invalidation | PENDIENTE |
| PhaseX.7 | PX7.13 | Token disabled by default | PASS | store/sqlite/store.go:2610 faucet_tokens.enabled = 0 | PENDIENTE |
| PhaseX.7 | PX7.14 | Admin override available | PASS | admin APIs can approve/reject/activate independently | PENDIENTE |
| PhaseX.7 | PX7.15 | Auto-approval default OFF | PASS | config.go: TokenAutoApprove defaults false, requires explicit SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE=true | PENDIENTE |
| PhaseX.7 | PX7.16 | Auth-before-RPC | PASS | faucet/persistent_service.go:1192-1195 validates challenge before RPC call | PENDIENTE |
| PhaseX.7 | PX7.17 | Bounded RPC timeouts | PASS | faucet/persistent_service.go:1196 context.WithTimeout(ctx, tokenAuthorityRPCTimeout) | PENDIENTE |
| PhaseX.7 | PX7.18 | In-memory fallback parity | PASS | InMemoryAdminService returns same error for unverified | PENDIENTE |

## Bloques de aceptación aún abiertos

- **X.1:** inspección documental y paridad de contratos frente al estado actual, sin inferirla de tests de paquetes.
- **X.2:** navegación real de frontend-admin, errores HTTP, autenticación y exposición de secretos.
- **X.3:** catálogo dinámico y precedencia config/SQLite, auditoría, rollback y clientes existentes.
- **X.4:** registro y desafío de wallet con integración externa real, caducidad y consumo único.
- **X.5:** campañas autorizadas, reservas, journal firmado, recuperación multiproceso, reorg/finality y ausencia de pago duplicado.
- **X.6:** ejecución completa por paquetes con inventario JSON y carrera, documentación y runbook.
- **X.7:** validación de autoridad/proxy/roles, revocación antes de activar y prueba RPC real diferida por autorización.

## Límites de esta matriz

La ejecución transversal y las regresiones no sustituyen pruebas EVM reales, integración de Wallet, validación del frontend en navegador, corrida SQLite completa con atestación JSON ni SIGKILL dentro de la llamada COMMIT. Los porcentajes históricos 82% / 18% no son cobertura medida.
