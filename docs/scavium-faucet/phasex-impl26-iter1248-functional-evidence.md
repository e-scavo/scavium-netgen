# Impl26 iter1231–1232 — atestación individual conservadora

- Paquetes Go PASS: 4; pruebas top-level ejecutadas y PASS: 569; SKIP: 0.
- **Evidencia focalizada** no significa aceptación integral del requisito. Requisitos no vinculados permanecen pendientes.
- Se valida la identidad exacta de cada test y sus eventos RUN/PASS; no se atribuye cobertura por nombres aproximados.

| Requisito | Evidencia comprobada | Estado |
|---|---|---|
| PX1.1 | — | PENDIENTE de atestación individual |
| PX1.2 | — | PENDIENTE de atestación individual |
| PX1.3 | — | PENDIENTE de atestación individual |
| PX1.4 | `faucet/TestIdempotencyOmittedTokenMustMatchConfiguredDefault` | EVIDENCIA FOCALIZADA (no cierre) |
| PX2.1 | `httpapi/TestAdminRequiresToken`, `httpapi/TestAdminWrongToken` | EVIDENCIA FOCALIZADA (no cierre) |
| PX2.2 | `httpapi/TestPublicTokensRejectsUnsupportedMethod` | EVIDENCIA FOCALIZADA (no cierre) |
| PX2.3 | — | PENDIENTE de atestación individual |
| PX3.1 | — | PENDIENTE de atestación individual |
| PX3.2 | — | PENDIENTE de atestación individual |
| PX3.3 | — | PENDIENTE de atestación individual |
| PX3.4 | `httpapi/TestPublicTokens` | EVIDENCIA FOCALIZADA (no cierre) |
| PX3.5 | `faucet/TestPersistentReadServiceRejectsInvalidTokenBeforeCaptcha` | EVIDENCIA FOCALIZADA (no cierre) |
| PX3.6 | `httpapi/TestAdminSensitiveActionsEmitStructuredAuditLog` | EVIDENCIA FOCALIZADA (no cierre) |
| PX4.1 | `httpapi/TestPhaseXHandlerWiresInMemoryRegistrationToAdmin` | EVIDENCIA FOCALIZADA (no cierre) |
| PX4.2 | `faucet/TestTokenRegistrationRequiresWalletProofIter44` | EVIDENCIA FOCALIZADA (no cierre) |
| PX4.3 | `admin/TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate` | EVIDENCIA FOCALIZADA (no cierre) |
| PX4.4 | `admin/TestInMemoryAdminServiceRegistrationApprovalRejectsDuplicateDynamicToken` | EVIDENCIA FOCALIZADA (no cierre) |
| PX4.5 | `admin/TestAuditLogAppendAndRecent` | EVIDENCIA FOCALIZADA (no cierre) |
| PX4.6 | `httpapi/TestWalletChallengeEndpoint`, `faucet/TestInMemoryInvalidTokenDoesNotConsumeWalletChallenge` | EVIDENCIA FOCALIZADA (no cierre) |
| PX5.1 | `httpapi/TestAdminCampaignEndpointsRequireAuth` | EVIDENCIA FOCALIZADA (no cierre) |
| PX5.2 | `faucet/TestInMemoryInvalidTokenDoesNotConsumeWalletChallenge` | EVIDENCIA FOCALIZADA (no cierre) |
| PX5.3 | `admin/TestInMemoryOwnerCampaignRequiresOwnedToken` | EVIDENCIA FOCALIZADA (no cierre) |
| PX5.4 | `admin/TestSQLiteReadAdminServiceRollsBackCampaignDisableWhenAuditFails` | EVIDENCIA FOCALIZADA (no cierre) |
| PX5.5 | `admin/TestSQLiteReadAdminServiceRollsBackCampaignCreateWhenAuditFails` | EVIDENCIA FOCALIZADA (no cierre) |
| PX6.1 | — | PENDIENTE de atestación individual |
| PX6.2 | `httpapi/TestAdminRuntimePolicyRequiresAuthAndValidJSON` | EVIDENCIA FOCALIZADA (no cierre) |
| PX6.3 | — | PENDIENTE de atestación individual |
| PX6.4 | — | PENDIENTE de atestación individual |
| PX7.1 | — | PENDIENTE de atestación individual |
| PX7.2 | `chain/TestValidateChainIDMatch`, `chain/TestValidateChainIDMismatch` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.3 | `chain/TestVerifyERC20Owner` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.4 | `chain/TestAuthority1032MetadataRecheckedBeforeEvidence` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.5 | `chain/TestAuthority1027RejectsDelegatedAndPush0ProxyBytecode` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.6 | `chain/TestVerifyERC20Role` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.7 | — | PENDIENTE de atestación individual |
| PX7.8 | — | PENDIENTE de atestación individual |
| PX7.9 | — | PENDIENTE de atestación individual |
| PX7.10 | — | PENDIENTE de atestación individual |
| PX7.11 | `chain/TestAuthority1102RejectsReorgAfterFinalGrant` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.12 | `chain/TestAuthority1109DoesNotFallbackAfterOwnerRPCFailure` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.13 | — | PENDIENTE de atestación individual |
| PX7.14 | `httpapi/TestVerifiedActivationHTTPWithSQLiteAndRPC` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.15 | — | PENDIENTE de atestación individual |
| PX7.16 | `faucet/TestPersistentTokenRegistrationAuthenticatesBeforeAuthorityRPC` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.17 | `chain/TestAuthority972CancelAtLastMetadataRPCFailsClosed` | EVIDENCIA FOCALIZADA (no cierre) |
| PX7.18 | `faucet/TestInMemoryReadServiceRejectsNativeWalletRegistrationBeforeProof`, `faucet/TestPersistentReadServiceRejectsNativeWalletRegistrationBeforeProof` | EVIDENCIA FOCALIZADA (no cierre) |

**Resultado:** 29/46 requisitos con evidencia focalizada ejecutada; 17/46 pendientes de mapeo; **0/46 certificados integralmente por esta ejecución**.

No incluye navegador, Wallet externa, RPC EVM real, SQLite completo ni interrupción dentro de COMMIT.
