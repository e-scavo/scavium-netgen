# SCAVIUM — Continuidad TESTNET RC — corte 6573

Fecha de aceptación: 17 de diciembre de 2026 (UTC). Documento complementario de continuidad; no sustituye ni modifica los manifiestos sellados del corte 6573.

## 1. Bases y objetivo obligatorio

- Faucet PhaseX/Phase30, Implementación 26, DEV y TESTNET: 6573, despliegue aceptado por operador. ZIP aplicado: `scavium-netgen-phaseX.impl26.iter6573.implementado(1).zip`.
- Wallet Phase 10 impl26.1: `scavium-wallet-impl26.1.implementado.zip`; 267 pruebas focales PASS, analyze limpio, revisión Windows aceptada.
- Contrato económico 6572 r2 congelado. X.5 histórico 82%; no recalculado.
- Referencia normativa: `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_TESTNET_RC.md`, X.5, HANDOFF, PROXIMA_TAREA y PROMPT_MAESTRO del corte 6573.
- Objetivo: terminar el producto para pruebas externas TESTNET; P0/P1 se corrigen, P2/P3 se registran y difieren. Mantener repositorios independientes y coordinación efectiva; no generar versiones sin cambios necesarios. Mantener incrementales acumulativos, pruebas focalizadas y auditoría; reservar suite integral/race para RC4.

## 2. Evidencia aceptada

Primer reclamo real histórico 43/43 PASS; nueva auditoría independiente 52/52 PASS, exit 0. El operador ejecutó `scavium-scprov1-6573-rc12-readonly.py` en VPS TESTNET el 17/12/2026 y remitió el log. El snapshot SQLite relevante permaneció sin cambios. R01/R02 coincidieron en receipts, gas y balances en bloque común 9488239, hash `0xbf64f4d1fc733246ba887e0920e0d3e4fbdce55eaf9927944fca3d5a68a13504`.

Token `sctest-provisional-1` (SCPROV1), campaña `scprov1-pilot-1`, chain 1987374788. Operaciones observadas: hold campaña y token, release campaña con hold heredado, release token sin reactivación automática, negativa previa por falta de crédito, recarga ERC20, reactivación independiente token/campaña, desactivación voluntaria token, curaduría, suspensión y restauración sin reactivación automática. Cuatro receipts administrativos (audit 19–22); moderación audit 25,27,28; nueve receipts managed históricos y nuevos preservados; tres auditorías de transición owner vinculadas. Motivos libres de hold/release registrados; moderación registra acción, actor y estado, no motivo libre.

- Claim original `claim_978235982be99396dc00d6da826329f1`, tx `0x99ed17037a6dace8e3a94919229d1e2572274a9c1a5c66d242a4e53efc82ca42`. Un único reclamo y pago; recuperación GET PASS.
- Recarga `0x48997ab81abd44ddf015d547c8421a18d3cb2e3fb788650be520ea8b460fc619`, bloque 9485816; transferencia exacta canónica en ambos RPC.
- ERC20 acreditado 2e18, distribuido 1e18, disponible 1e18; SCV acreditado 600000000 wei, gastado 46727000, disponible 553273000; reservas activas cero; gasUsed 46727, precio efectivo 1000 wei. Obligación SCV compartida 1101746000 wei; ambos contratos protegidos con saldo 1e18 cada uno. SCTEST1 preservado.
- Estado final: publicación curated y published=true; distribución deshabilitada; sin hold, sin autorización efectiva de campaña; Wallet resume_required tras restauración. Mantener este estado; no repetir depósitos, reclamos ni activaciones aceptados.

## 3. Gates y límites

RC0 cerrado. RC1/RC2: cierre formal del alcance SCPROV1 anterior, NO cierre integral de los gates. El propio verificador excluye matriz de roles y multiplataforma. El runner 6573 probó localmente SQLite real y RPC sintético: recargas ERC20/SCV, edición, invitaciones, allowlists, hold/release, moderación y persistencia. No convertir esas pruebas en aceptación TESTNET real. Antes de declarar RC1/RC2 completos, contrastar evidencia previa de edición managed, scopes invite/allowlist, recarga SCV, permisos y matriz de roles; cubrir únicamente huecos efectivos según criterio RC, evitando mutaciones innecesarias. Avanzar RC3 en paralelo si hay dependencias externas.

RC3: Windows circuito principal aceptado; validar Linux, Android, Web, incluyendo firma, almacenamiento/journals, recuperación, precisión, CORS y smoke real. iOS diferido. RC4: compilaciones y distribución, instalación/actualización reproducible, documentación de testers, configuración, backup/rollback, integrales y race acordados, acta operador. RC externo sólo con RC0–RC4 satisfechos y sin P0/P1 abiertos.

## 4. Backlog diferido y condiciones de retorno

| ID | Gate / clase | Evidencia e impacto | Mitigación y retorno |
|---|---|---|---|
| RC2-UI-01 | P2 provisional | Audit reason deshabilitado en Token publication; texto anterior visible. API no admite motivo libre; auditorías 25/27/28 registran acción/actor/estado. | No repetir operaciones. Aclarar UI, evaluar motivo libre después de RC; elevar si requisito obligatorio de auditoría no satisfecho. |
| RC1-UI-01 | P2 provisional | Wallet muestra enabled financiero mientras catálogo admin_hold/resume_required. | Priorizar estado efectivo, no interpretar funded como permiso; corregir si induce autorización insegura. |
| RC2-UI-02 | P3 | Frontend administrativo básico por decisión del operador. | Rediseño posterior a RC. |
| OPS-01 | P2 provisional | context canceled durante shutdown solicitado; systemd detuvo correctamente. | Mejorar logging en consolidación posterior; elevar ante caída espontánea. |
| OPS-02 | P2 | Metadatos dev/unknown y texto SACVIUM. | Revisar en RC4 empaquetado/metadatos. |
| OPS-03 | Observación | SQLite_BUSY corregido 6572.1, desplegado; nueva contención real no observada. | No forzar contención; elevar P1/P0 ante caída o efecto económico. |
| OPS-04 | Diagnóstico | 503 funding_read y 404 compatibility transitorios históricos. | Correlacionar si reaparecen; no atribuir sin evidencia. |
| HIST-01 | Evidencia | Autoridad histórica bloque 9419950 no disponible; audit original 6571.1 ausente. | Mantener limitación, no certificar ni reconstruir evidencia ficticia. |
| MAINNET-01 | Infraestructura | Segunda VPS Faucet pendiente, custodia, independencia formal RPC/QBFT, recuperación distribuida. | Diferidos según documento RC; R01/R02 no equivalen a segunda VPS. |
| ECON-01 | P3 | Retiros/devoluciones autónomas fuera de 6572 r2. | Alcance independiente aprobado antes de generalizar Mainnet. |

## 5. Evidencias a incorporar en próximo incremental

Conservar este documento y los archivos `scavium-scprov1-6573-rc12-readonly.py`, `SCAVIUM_Faucet_Impl26_RC12_verifier_local.log` y `SCAVIUM_Faucet_Impl26_RC12_TESTNET_Corte6573.log` como evidencia complementaria del corte 6573, sin modificar retrospectivamente archivos sellados. El log TESTNET procede del texto remitido por el operador. No se generó un corte nuevo, ni se cambió código, ni se ejecutaron operaciones remotas en esta entrega documental.

## 6. Prompt de inicio del próximo chat

Continuar SCAVIUM Faucet Implementación 26 desde ZIP aplicado 6573 y Wallet Phase 10 impl26.1. Leer primero SCAVIUM_Faucet_Impl26_TESTNET_RC.md del repositorio y este handoff RC12. El objetivo inmediato es TESTNET Release Candidate, no Mainnet ni endurecimiento indefinido. La aceptación independiente SCPROV1 52/52 exit 0 está cerrada para su alcance; no repetir operaciones económicas. Revisar únicamente huecos efectivos RC1/RC2 y avanzar RC3 (Linux, Android, Web) y preparación RC4 en paralelo cuando sea viable. Corregir P0/P1, registrar y diferir P2/P3. Mantener contrato 6572 r2, numeración Impl26, ZIP incremental acumulativo, múltiples ciclos reales de implementación y pruebas focales, auditoría y continuidad; distinguir evidencia sintética de real. No aumentar X.5 sin evaluación ponderada. Informar concretamente qué está cerrado, qué falta y si hay que aplicar un incremental. No generar entregas independientes de cada repositorio si no requieren intervención.
