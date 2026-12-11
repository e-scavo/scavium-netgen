# SCAVIUM Faucet — Implementación 26 / PhaseX — Auditoría de admisión 6567

Fecha: 2026-12-11. Fuente: ZIP aplicado 6566 SHA256 `270cba01c40a83d2f2aaf54a4f74ea670580500da91d027d779320509767068d`.

## Recorrido revisado

Se leyeron `.agent/rules.md`, features/roadmaps del proyecto, config, app wiring de CAPTCHA/riesgo, handler público/challenge/claim, servicios persistente/memoria, wallet proof, SQLite claim+wallet/budgets, guardias financieras, contratos 6564–6566, frontend CAPTCHA, iputil y observabilidad; también runners/verificadores históricos. La fuente real confirma CAPTCHA antes de Wallet Proof en 6566.

| Control | Base y decisión del corte |
| --- | --- |
| CAPTCHA | `PersistentReadService.verifyCaptcha` era anterior a la proof. Se añade decisión explícita de modalidad; el modo anterior llama al mismo verificador. No se modifica proveedor ni frontend. |
| Firma | `verifyClaimWalletProof` lee/verifica sin consumir. Se reutiliza antes de la excepción y se conserva la comprobación tardía. No se cambia criptografía ni mensaje. |
| Atomicidad | SQLite `CreateClaimWithWalletChallenge*` y `createClaimWithBudgetsAndWallet` conservados. Consumo condicional, expiry, claim y reservas en una transacción. |
| Recuperación | Lookup idempotente sigue antes de CAPTCHA/proof para reclamo ya existente. Mismo key/contexto recupera; nuevo key no reutiliza proof. |
| Bloqueo/antifraude | Blocklist IP/address/fingerprint, riesgo/honeypot, cooldown, límites, token/campaña, presupuesto y financiación continúan en el recorrido. |
| Challenge | No había límite propio Go de emisión. Se agrega guardia compartida entre aliases, IP+global concurrente y acotada; sin quota de address no autenticada. |
| Config efectiva | Objeto aditivo versionado; capacidades reales de store antes de anunciar modo firmado. Memoria no anuncia modo sin su pipeline productivo. |
| Web/nativo | Modo firmado explícito sólo para integración Desktop/Android; Web conserva CAPTCHA. Origin/Sec-Fetch son veto adicional, nunca identidad o atestación. |
| Logs | Modo de vocabulario cerrado y etapas `wallet_proof`/`signed_admission` con request ID. No se registra CAPTCHA como aprobado cuando se omitió. Sin firma/challenge/token/secreto/query. |
| Canonicalidad | Ningún cambio en verificación RPC publicada, financiación, recuperación o guardia Besu/QBFT; se ejecutan regresiones. |

## Ciclos internos reales

1. Baseline 6566: verificador histórico PASS; SDK Go1.23.2 verificado contra SHA oficial ya documentado. Auditoría independiente del orden y limitación de challenges.
2. Implementación de política, config pública, veto de transporte y guardia; pruebas nuevas iniciales. Se corrigieron expectativas de test (CAPTCHA sigue 422; motivos financieros filtrados) sin alterar contratos productivos para acomodarlas.
3. Auditoría independiente del código; ampliación de pruebas a falta de gas/campaña deshabilitada y privacidad de diagnóstico. Concurrencia reproduce error SQLite después de commit ya existente; se exige un único claim durable y recuperación idempotente, no éxito HTTP ficticio.
4. Selecciones focales con defaults y anteriores contratos, dos pasadas; formateo/imports antes de sellar. Verificador nuevo, historia exacta y negativos; ZIP aplicado sobre extracción limpia 6566, verificado de nuevo. Los resultados efectivos se adjuntan; no se sustituyen por simulaciones de éxito.

## Hallazgos preservados, sin desviar el corte

- Un ERROR de encolado postcommit puede devolver 500 aun con claim durable. Se demuestra recuperación con clave original; no se cambia la arquitectura de cola. El test sólo acepta la alternativa BUSY/LOCKED tipada en esa etapa, nunca un fallo arbitrario.
- El rechazo histórico de crédito SCV de campaña insuficiente conserva su envelope anterior. Ningún fallo concede el nuevo modo ni omite reservas.
- La firma no impide creación masiva de identidades. Continúan controles de cuotas/riesgo y fondos; no se declara prueba de humanidad.
- Guardias de emisión locales al proceso: restart resetea contadores; no retención/borrado de SQLite ni quota distribuida. Esto no sustituye un segundo Faucet para failover.
- No existe atestación nativa. El veto de cabeceras cubre solicitudes con indicios de navegador y no garantiza excluir proxies. Requisito Web aplicado en contrato de cliente y flujo HTTP ordinario; limitación explícita.

## Integridad de entrega

Preimágenes exactas de cada archivo existente intervenido; manifiesto cerrado con SHA256; prefijo íntegro de auditoría 6566 (2775378 bytes, SHA `b9ebd9e8bcff429511759345dfa199f4baa8bfb1c1fc81e6b78498e1420c3977`). Reproducción del verificador 6566 sobre árbol histórico y toda su cadena. Copias independientes; no `os.link`, ni aceptar nuevos hashes mediante re-sellado automático en el verificador. Cambiar timeout mediante entorno, nunca editando scripts sellados.

## Alcance operativo

Sólo fuentes y tests aislados. No RPC/servicios remotos, ningún despliegue, depósito, acreditación, activación o reclamo real. La campaña activada/financiada se toma del estado reportado por el usuario, no de una nueva lectura live realizada por esta entrega. Estado remoto sigue 6566 hasta autorización independiente.
