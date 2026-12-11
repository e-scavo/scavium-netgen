# SCAVIUM Faucet — Implementación 26 / PhaseX — Handoff 6567

## Base y finalidad

Aplicar el incremental parcial 6567 sobre el ZIP acumulativo completo 6566 ya aplicado. No aplicar sobre 6565 ni sustituir/verificar hashes a mano. Nueva política configurable de claims firmados para Wallet Desktop/Android; Web y frontend público siguen CAPTCHA. No afecta contratos financieros 6564–6566.

## Cambios

- `SCAVIUM_FAUCET_CLAIM_ADMISSION_POLICY=captcha` predeterminado; opt-in explícito `captcha_or_wallet_proof`.
- POST claim acepta `admission_mode=wallet_proof` sólo con proof válida y escritura atómica. Omitir el campo conserva el comportamiento anterior.
- GET config publica `claim_admission` versionado, capacidad efectiva, Web/CAPTCHA y `platform_attested=false`.
- Veto conservador Origin/Sec-Fetch no autoriza ni atesta plataformas.
- Guardia nueva de emisión de challenges: 60/IP/min, 600 globales/min por instancia, compartida entre aliases.
- No se cambia consumo atómico, idempotencia, cuotas del claim, reservas ni distribución.

## Lectura Wallet

1. `SCAVIUM_Faucet_Impl26_WALLET_CLAIM_ADMISSION_Corte6567.md`.
2. Contratos ya vigentes `SCAVIUM_Faucet_Impl26_WALLET_RECONCILIATION_Corte6566.md`, `SCAVIUM_Faucet_Impl26_WALLET_CANONICALITY_Corte6565.md`, `SCAVIUM_Faucet_Impl26_WALLET_IMPL19_API_Corte6564.md`.

Partir de Wallet impl21.3.1 aceptada. Cambiar sólo integración de admisión que corresponda; no fusionar repositorios ni rehacer financiación/journals. Frontend público no requiere cambio de JS ni nuevo CAPTCHA site key.

## Estado operativo

Usuario informó financiación ERC-20/SCV, conciliación y activación completadas. Primer claim bloqueado por CAPTCHA. TESTNET permanece 6566 durante desarrollo; 6567 requiere autorización independiente de despliegue y cambio de política. No se ejecutó ninguna operación remota o financiera. El primer reclamo real también requiere autorización propia. Firma la cuenta reclamante, no el owner por delegación.

## Continuidad

Verificador nuevo reconstruye 6566 mediante preimágenes y copias, sin modificar scripts históricos. Usar runner 6567, timeout por entorno y ZIP exacto. Los logs se entregan. No crear un incremental correctivo de formato ni recomputar hashes en DEV: si apareciera divergencia, el verificador entrega ruta/SHA esperado/real para investigarla.
