# SCAVIUM — Registro maestro coordinado de continuidad
Revisión 1 — 19/12/2026 — Faucet Impl26/6575 y Wallet Phase10/26.5.2. Copia idéntica en ambos repositorios, `docs/scavium_coordination_register.md`. Aprobación de la consolidación documental por el operador en esta conversación; la adopción de cada incremental requiere aplicación/verificación local. No reabre Phase 10 ni autoriza acciones remotas.

## 1. Fuente de verdad y control de alcance

| Repositorio | Base completa recibida | SHA256 |
|---|---|---|
| Faucet | scavium-netgen-phaseX.impl26.iter6574.implementado.zip | 69222ab71abd8561416ead050501cb98f9b4917ad872ead18801f7fa42a24e58 |
| Wallet | scavium-wallet-phaseX.impl26.5.1(1).zip | ec1535a0afc8dc7c62a8c6b2895dcb34f72e35c0408d5673f4d6118dd6eaefb1 |

Contrato congelado 6572 r2, SHA256 9e292cfa66df0207ecba84963f674a98275126c023fac66905d2a7119b7df973. TESTNET chain 1987374788 (0x7674eec4), R01/R02 HTTPS, Faucet HTTPS y Wallet Web HTTPS ya autorizada. Wallet 0.2.3+2 / MSIX 0.2.3.2; SDK Flutter 3.41.5/Dart 3.11.3. No autorizar cambios de URL/origin, seguridad, versiones, tags, claves o infraestructura por esta acta. El operador confirma commit Wallet a main; no se verificó Git remoto de ninguno. Los ZIP son fuente de verdad del código; este registro coordina estado, no reemplaza contratos, hechos históricos ni manifiestos. Si hay discrepancia, conservar evidencia, registrar conflicto y resolver con operador antes de cambiar estado.

**Regla de precedencia:** las evidencias fechadas posteriores superseden exclusivamente el estado probado, no las condiciones ni las excepciones de los documentos anteriores. No ejecutar prompts/commands viejos como tareas actuales. No reescribir auditorías ni regenerar hashes históricos. El RC de Wallet y el RC conjunto no son equivalentes. PhaseX es carril permanente, no un proyecto con denominador infinito.

### Progreso y evidencia
- Wallet Phase10: 5/5 paquetes aceptados (100% alcance funcional y release-readiness TESTNET controlada con excepciones); 26.5 complementaria 100% en alcance acordado. No implica certificación pública, Mainnet o iOS.
- Faucet X.5: 82% completado / 18% pendiente histórico. No hay matriz ponderada nueva auditada; no estimar porcentaje por checks, líneas, gates o número de pendientes. Nueva ponderación sólo con denominador, pesos, pruebas y decisión del operador.
- RC conjunto: RC0 aceptado; RC1/RC2 evidencia complementaria operativa pendiente; RC3 cuatro plataformas aceptadas funcionalmente por operador y CORS 6574 desplegado, con excepciones; RC4 Wallet cerrado, consolidación Faucet y acta conjunta abiertas. RC externo NO certificado. Mainnet NO certificada.
- Estado de evidencia: LOCAL = pruebas controladas/sintéticas, OPERADOR = transcript/capturas/confirmación suministrada, LIVE = operación verificada en alcance y versión descritos, PENDIENTE = no demostrada; DIFERIDO = obligación retenida con autorización o propuesta explícita; BLOQUEADO = dependencia; FUTURO = alcance no aprobado. Nunca convertir un skip, timeout, advertencia, declaración del operador o éxito de build en prueba independiente de seguridad.
- P0 crítico (integridad/solvencia/doble pago/pérdida/acceso indebido), P1 función esencial insegura o incompleta: corrige antes del RC. P2 robustez/observabilidad/ergonomía, P3 ampliaciones: diferir. Un pendiente de evidencia puede bloquear acta sin ser defecto de código. Clasificaciones nuevas de este registro son propuestas de planificación salvo las ya acordadas en fuente normativa.

## 2. Fuentes históricas verificables (rutas relativas al repositorio indicado)
| Clave | Repo / ruta |
|---|---|
| F-RC | Faucet: docs/scavium-faucet/SCAVIUM_Faucet_Impl26_TESTNET_RC.md |
| F-MAT | Faucet: docs/scavium-faucet/SCAVIUM_Faucet_Impl26_RC_MATRIZ_Corte6574.md |
| F-RUN | Faucet: docs/scavium-faucet/SCAVIUM_Faucet_Impl26_RC_RUNBOOK_Corte6574.md |
| F-X5 | Faucet: docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6574.md |
| F-HIST | Faucet: docs/scavium-faucet/evidence/6573-rc12/SCAVIUM_Faucet_Impl26_RC12_HANDOFF_Corte6573.md |
| F-AUD | Faucet: docs/scavium-faucet/phasex-impl26-static-implementation-audit.md |
| F-OLD | Faucet: docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6569.5.md |
| F-ROAD | Faucet: docs/scavium-faucet/implementation-roadmap-after-phase19.md |
| F-EXT | Faucet: docs/scavium-faucet/phasex-extensions-roadmap.md |
| W-WEB | Wallet: docs/phase10_impl26_2_web_acceptance.md |
| W-UX | Wallet: docs/phase10_impl26_3_1_rc4_acceptance.md |
| W-FUNC | Wallet: docs/phase10_impl26_3_3_rc4_closure.md |
| W-RC | Wallet: docs/phase10_impl26_4_release_readiness.md |
| W-SIGN | Wallet: docs/phase10_impl26_4_3_closure.md |
| W-LIN | Wallet: docs/phase10_impl26_5_1_distribution_closure.md |
| W-REL | Wallet: docs/release.md |
| W-ROAD | Wallet: docs/phase10_scavium_wallet.md |
| W-OWNER | Wallet: docs/phase10_impl26_handoff.md |

## 3. Evidencias cerradas que NO se repiten

| ID | Evidencia aceptada | Límite |
|---|---|---|
| C-01 | SCPROV1: primer claim 43/43; RC12 52/52 exit 0; único pago, recarga ERC20, balances/receipts dual RPC, recuperación GET, cero reservas; curaduría, suspension, restore, hold/release, reactivación independiente, disable | F-HIST; estado final histórico curated/published, sin hold, distribución false, resume_required. No repetir ni modificar SCPROV1/SCTEST1. |
| C-02 | SCTEST1: APPLY, replay idempotente y POST-APPLY aceptados; 2 acreditados, 1 distribuido, 1 disponible | F-OLD; no reconstruir contabilidad ni volver a aplicar. |
| C-03 | Tres roles AUTHENTICATED read-only (6533), 306 negativas/33 rutas/3 roles por pasada 6574 y transiciones admin reales RC12 | F-MAT, F-HIST. No afirmar POST negativos live ni volver a mutar para demostrar roles. |
| C-04 | 6574 CORS PUT narrow fix local; despliegue y 44/44 CORS y readiness 4/4 confirmados en Wallet 26.2 | W-WEB; supersede pendiente despliegue/CORS en F-MAT, no demuestra PUT firmado real de edición privada. |
| C-05 | Windows, Web, Linux y Android funcionales; MAX, exactitud/fee y rechazo saldo completo; transferencias SCV/ERC20 reales confirmadas por operador | W-FUNC/W-UX; receipt independiente W-02 no realizado. Web journal local, no sincronización remota prometida. Bloqueo Web al perder foco no es defecto sin nueva evidencia. |
| C-06 | Wallet VM 486 PASS, 1 browser-only skip y analyzer limpio históricos | W-FUNC; Chrome específico no PASS. |
| C-07 | CI 26.4.2 run 50507545628 Android/Windows candidato SHA256 7c231bb6f7253e165a178054938d01d34b7e3ed047a3411468354a85c137d282, APK/AAB y alias original match, MSIX excepción | W-SIGN; evidencia de ese candidato, no de nuevos bytes. |
| C-08 | CI 26.5 run 50526299410 commit 97b8538f549b2a8145d746c3a06fc08340f2e9d9, 5/5 jobs, 53/53 focales, 12 archivos/11 sumas, SHA256 aab16d0eb9cab88d8b3fd8f66dd52508bde32103752553592eb9bb7cca676885; DEB instalado y portable lanzado en WSL | W-LIN; integridad no firma, GUI unlock no suite nativa limpia; Mesa no bloqueó. |
| C-09 | Reinicio systemd real aceptado, backup/restore aislado 6558, 6572.1 correctivo SQLite desplegado; dos RPC reales | F-X5/F-AUD; segunda VPS, nueva contención real e independencia formal siguen abiertos. |
| C-10 | Web despliegue 26.3 y hash JS aceptados; runtime sin cambios 26.5.1 | W-UX/W-FUNC; no redeploy para esta revisión. |

## 4. Inventario único de pendientes
Cada fila tiene ID permanente, dueño primario (W=Wallet, F=Faucet, J=conjunto, O=operador/infra), gate/alcance, estado, referencia y condición verificable de cierre. No reutilizar IDs; marcar CLOSED con evidencia y fecha o SUPERSEDED con sucesor, nunca borrar. Prioridad P2/P3 no se eleva a blocker salvo nueva evidencia. Filas FUTURO no autorizan implementación.

| ID | Dueño | Gate / prioridad | Estado | Pendiente y criterio de retorno/cierre | Fuente |
|---|---|---|---|---|---|
| F-01 | J | RC1, evidencia | PENDIENTE | Edición firmada metadata token fixture deshabilitado: preview/cancel sin mutación, PUT exact origin y versión, receipt, GET sin replay; comparar antes/después, sin tocar piloto. | F-MAT F-RUN |
| F-02 | J | RC1, evidencia | PENDIENTE | Edición de borrador de campaña, nombre, presupuesto, scope público/privado; autorización CAS, persistencia y recuperación. Sin activar distribución. | F-MAT F-RUN |
| F-03 | J | RC1, evidencia | PENDIENTE | Crear/deshabilitar invitación de fixture, comprobar max uses y recuperación; sin claim ni exposición de códigos. | F-MAT F-RUN |
| F-04 | J | RC1, evidencia | PENDIENTE | Añadir/quitar allowlist de fixture; persistencia, owner correcto, no acceso ajeno. | F-MAT F-RUN |
| F-05 | J | RC1, evidencia | PENDIENTE | Confirmar privacidad invite/allowlist y negativas owner ajeno, sin filtrar membership en discovery/error; usar pruebas locales de permisos y lecturas seguras, no mutar recursos ajenos. | F-MAT F-RUN |
| F-06 | J | RC1, evidencia | BLOQUEADO | Recarga SCV adicional real específica: inicial ya aceptada, refill ERC20 aceptado, SCV refill local probado. Sólo nuevo fixture y autorización económica separada; si no se exige, registrar decisión de excepción, no PASS. | F-MAT F-HIST |
| F-07 | J | RC2, evidencia | PENDIENTE | Contrastar Wallet/admin estado efectivo leído, hold heredado/resume_required, publicación vs autorización; reutilizar C-01/C-03, sin repetir transiciones. | F-MAT |
| F-08 | F | RC4/PX5.5 | PENDIENTE | Runner integral 6569_7 normal con inventario completo sin filtros/skips y logs/exit 0; failure/timeout INCOMPLETE. | F-RUN |
| F-09 | F | RC4/PX5.5 | PENDIENTE | Mismo runner --race general y criterios F-08, toolchain compatible. Focal race anterior no sustituye. | F-RUN |
| F-10 | F | RC4 | PENDIENTE | Guard canónico, build identificado 17 ejecutables en DEV, versión, procedencia Git vs manifest, SHA256SUMS y BUILD-INFO; no inventar reproducibilidad, no redeploy sólo por docs. | F-RUN |
| F-11 | J | RC4 | PENDIENTE | Acta final RC0–RC4, sin P0/P1 abiertos, hashes, instalación/actualización y respaldo/rollback/guía tester; registrar excepciones explícitas y alcance; operador autoriza candidato externo. | F-RC F-RUN W-LIN |
| F-12 | O | PX1 | DIFERIDO | No DB legacy genuina por primera instalación: no aplicable histórico; si aparece una DB real, plan/backup/migración/restore verificados. No inventar legacy. | F-X5 |
| F-13 | O | PX1/PX5.4 | DIFERIDO | Recuperación operativa adicional cuando gate lo requiera: backup consistente, restore aislado, identidad/reconciliación, procedimiento autorizado; evidencia previa C-09 conservada. | F-X5 F-RUN |
| F-14 | O | PX5.1/PX5.3 Mainnet | DIFERIDO | Custodia organizativa, roles/responsabilidades, hardware, custodios y autorizaciones reales, recuperación segura de claves; aprobar diseño y ejercicio controlado sin compartir secretos. Roles técnicos ya aceptados. | F-X5 F-RC |
| F-15 | O | PX5.4 Mainnet | BLOQUEADO | Segunda VPS Faucet real: diseño/implementación HA y ensayo de pérdida/failover, fencing y ausencia doble pago, reservas/journals, backups y recuperación distribuida; R01/R02 no sustituyen segunda VPS. | F-X5 F-RC |
| F-16 | O | PX6.1 Mainnet | DIFERIDO | Independencia administrativa/finalidad criptográfica QBFT operacional y prueba de quorum/autoridad; dual RPC canónico y SCPROV1 ya aceptados. | F-X5 F-RC |
| F-17 | O | HIST-01/PX6.1 | BLOQUEADO | Autoridad retrospectiva bloque 9419950 no disponible; conseguir evidencia histórica genuina o retener limitación, sin reconstrucción ficticia. | F-HIST F-X5 |
| F-18 | F | HIST-01 | BLOQUEADO | Audit original 6571.1 ausente; recuperar bytes originales contra seal, no reescribir manifests ni inventar audit. Shadow 6572.1 PASS sólo tras reparación autenticada de imports. | F-AUD F-X5 |
| F-19 | F | OPS-01 P2 | DIFERIDO | context canceled durante shutdown solicitado; clarificar logging si procede; elevar si caída espontánea. | F-HIST |
| F-20 | F | OPS-02 P2 | PENDIENTE | dev/unknown y texto SACVIUM: verificar metadatos/typo durante F-10; no atribuir commit inexistente ni cambiar funcionalidad por estética. | F-HIST F-MAT |
| F-21 | F | OPS-03 observación | DIFERIDO | 6572.1 SQLite_BUSY corregido/desplegado; observar nueva contención natural, sin forzar en VPS. Si caída, corrupción o duplicación, P1/P0 inmediato. | F-HIST F-AUD |
| F-22 | F | OPS-04 diagnóstico | DIFERIDO | 503 funding_read histórico no atribuido; correlacionar request/log cuando reaparezca, sin afirmar causa SQLite. | F-HIST |
| F-23 | F | OPS-04 diagnóstico | DIFERIDO | 404 compatibility transitorios: correlacionar si reaparecen, no filtrar existencia privada; no repetir economía por diagnóstico. | F-HIST |
| F-24 | J | RC1-UI-01 P2 | DIFERIDO | Diferenciar funded de permiso efectivo; revisar UI con F-07, elevar P1/P0 si permite autorización insegura. | F-HIST |
| F-25 | F | RC2-UI-01 P2 | DIFERIDO | Motivo libre curaduría/moderación: actualmente actor/acción/estado; aclarar UI y evaluar contrato post RC, elevar si obligación de auditoría. | F-HIST |
| F-26 | F | RC2-UI-02 P3 | FUTURO | Rediseño frontend administrativo, alcance separado posterior RC. | F-HIST |
| F-27 | F | X.5 gobernanza | PENDIENTE | Nueva matriz ponderada sólo con criterios/denominador aprobados y evidencia; mantener 82/18 histórico mientras no exista. | F-X5 |
| W-01 | W | RC4 Wallet P2 | DIFERIDO | Diagnosticar Chrome test/web_acceptance_26_2_test.dart >30 min con timeout y registro launch/compile/load/test; conservar lock/focus y seguridad, no repetir indefinidamente. | W-FUNC W-RC |
| W-02 | W | RC4 Wallet evidencia | DIFERIDO | Obtener hashes originales de transferencias SCV/ERC20 ya realizadas, verificador read-only dual RPC, canonical receipt, sender/target/calldata/log/fee/balances. No retransmitir. | W-FUNC W-RC |
| W-03 | O | iOS | DIFERIDO | Build, firma, instalación y smoke dispositivo real con tooling autorizado; no Apple Store PASS. | W-FUNC W-LIN |
| W-04 | W | P2 propuesta | DIFERIDO | Automatización adicional por dispositivo: storage seguro, lock, reinicio, recuperación y actualización; no declarar tests nuevos por evidencia histórica. | W-FUNC W-LIN |
| W-05 | W | CI P2 | DIFERIDO | Migrar Actions checkout/download/upload v4 Node20 metadata a versiones compatibles; validar CI completa y preservar tag/manual, firmas, manifiestos. No downgrade ni ocultar warnings. | W-SIGN W-LIN |
| W-06 | W | CI P2 | DIFERIDO | setup-java v4 deprecado: migración compatible y build Android con mismas claves/versión/toolchain; combinar con W-05 si seguro. | W-LIN |
| W-07 | W | CI P2 | DIFERIDO | Deprecaciones Node24 punycode/Buffer()/url.parse: revisar dependencias y upstream; registrar las que persistan sin ocultar mensajes. | W-SIGN W-LIN |
| W-08 | W | CI mantenimiento | DIFERIDO | Revisar futuras actualizaciones VS/Flutter/deps; pin windows-2022/VS17.x conservado, actualizar sólo con prueba de matriz completa. | W-REL |
| W-09 | W | Android P2 | DIFERIDO | Java 8 source/target warnings no bloqueantes; actualizar sólo con compatibilidad Gradle/plugins y regresión. | W-FUNC |
| W-10 | W | Distribución Linux | DIFERIDO | DEB instalación en Ubuntu 24.04 amd64 nativa limpia con dependencias/Secret Service; WSL launch PASS no prueba host nativo limpio. | W-LIN |
| W-11 | W | Distribución Linux | DIFERIDO | Upgrade/removal/reinstall de DEB y portable sin perder datos; respaldo cifrado y restore fixture antes de actuar. | W-LIN |
| W-12 | W | Linux P3 | FUTURO | Destinos adicionales sólo con matriz y dependencias explícitas; no prometer compatibilidad universal. | W-LIN |
| W-13 | W | Linux P3 | FUTURO | Firma DEB y repositorio APT propio, distribución/actualización segura si se aprueba. | W-LIN |
| W-14 | W | Linux P2 | DIFERIDO | EGL/MESA/ZINK/cursor WSL: diagnóstico sólo si problema reproducible, no atribuir causa sin evidencia. | W-LIN |
| W-15 | W | MSIX confianza | DIFERIDO | Comparar signer con PFX original autorizado en entorno seguro; SignTool /pa falló (exit1), self-issued CN=SCAVO Technologies thumbprint AB6C34C720320DDC815A19EA427CC9D56B7ED257, vigencia hasta 23/03/2027. Atestación operador limitada TESTNET, nunca PASS criptográfico. | W-SIGN |
| W-16 | W | Distribución externa | PENDIENTE | Verificar firma y confianza MSIX exacto candidato definitivo, instalar/actualizar en equipo autorizado; resolver confianza/renovación antes de distribución general. No saltar checks ni instalar raíz no verificada. | W-SIGN W-LIN |
| W-17 | W | Android distribución | PENDIENTE | APK/AAB nuevos: verificar apksigner/jarsigner, comparar certificado original (SHA256 3f6f193361d15e169233af97a3a34609a6baf5f0f9bb2dad784a37b37dc3d1aa); instalar/actualizar exacto y preservación de datos. C-07 no demuestra bytes C-08. | W-SIGN W-LIN |
| W-18 | O | Publicación | PENDIENTE | Decidir versión nueva, verificar candidato exacto, autorizar nuevo tag/draft y publicación manual. No mover v0.2.3; branch dispatch manual no publica. | W-REL W-LIN |
| W-19 | O | Distribución P3 | FUTURO | Microsoft Store y Google Play/Apple distribución, metadata/políticas y revisión de firma cuando se apruebe alcance. | W-REL |
| W-20 | W | Signing hardening P2 | DIFERIDO | CLI privada evita logs/persistencia; inspección privilegiada de procesos aún posible. Entorno aislado, revisar/rotar credenciales DEV reutilizadas si aplica, no exponer secrets. | W-RC |
| J-01 | J | ECON-01 P3 | FUTURO | Retiros/devoluciones autónomos y resolución de rotación permanente incompatible requieren contrato económico separado, ledger/solvencia/autoridad y autorización; no parte de 6572 r2. | F-HIST F-AUD W-OWNER |
| J-02 | J | Mainnet | DIFERIDO | Nueva matriz de certificación Mainnet independiente: F-14/F-15/F-16, seguridad económica, infra, signing/trust, aceptación desastre distribuido y operador; nunca inferir de RC TESTNET. | F-RC W-SIGN |
| J-03 | W | P3 | FUTURO | WalletConnect/dApps, nuevo alcance y modelo de permisos/firma. | W-RC W-REL |
| J-04 | W | P3 | FUTURO | Besu/RPC local desktop: propuesta del operador en conversación, no requisito de Phase10; diseño recursos/seguridad/actualización separado. | W-RC |
| J-05 | W | P3 | FUTURO | Actualización automática, telemetría/diagnóstico remoto: alcance, privacidad y consentimiento separados. | W-REL |
| J-06 | F | Stage4 P3 | FUTURO | Multi-network/multi-wallet, multi-instance, locks distribuidos, Redis/PostgreSQL; diseñar compatibilidad y HA, no asumir que PostgreSQL es requisito del RC. Relacionado F-15. | F-ROAD |
| J-07 | F | Stage4 P3 | FUTURO | Hot/cold automation, refill tesorería, replacement avanzado de tx; política de riesgos y cadena primero. | F-ROAD |
| J-08 | F | Stage4 P3 | FUTURO | Webhooks, audit tamper-evident, reporting/export y analítica, observabilidad externa y retención/rotación logs; auditar capacidades ya implementadas antes de definir huecos. | F-ROAD |
| J-09 | J | RC4 | PENDIENTE | Identificar documentación de uso/soporte, respaldo cifrado Wallet restore probado en fixture y backup/rollback Faucet. No copiar SQLite activa ni revertir DB tras posibles commits; no pedir secrets a testers. | F-RUN W-REL |

## 5. Hoja de ruta obligatoria (no autorización de acciones)
1. Aplicar y verificar esta consolidación en ambos repositorios, comprobar igualdad del registro. Si uno falta, registrar desfase; no declarar sincronizado.
2. Cerrar primero F-01 a F-07 (sesión única aislada, cubrir sólo huecos; F-06 requiere autorización aparte). Mantener C-01/C-02 inmutados. No esperar F-15/F-16/iOS. Si se detecta P0/P1, detener flujo afectado, conservar evidencia y corregir en repo responsable.
3. En paralelo, F-08/F-09/F-10/F-20 y J-09 en DEV operador; no hacer integral/race por cada parche focal. Comandos históricos F-RUN vigentes en alcance, no repetir despliegue ni CORS ya evidenciado. Flutter integral histórico C-06 retenido; correr nuevamente sólo si cambia runtime o se exige evidencia del candidato exacto, no por docs.
4. W-01/W-02 y W-05–W-09/W-20 como mantenimiento separado no bloqueante TESTNET controlada; W-16/W-17 antes de distribución general. W-10/W-11 si se requiere compatibilidad nativa/upgrade amplia. iOS permanece diferido. Cualquier excepción adicional necesita decisión escrita del operador.
5. F-11 con comprobación RC0–RC4, matriz de resultados y limitaciones, J-09 y aceptación operador. Para testers externos, validar el instalador exacto y confianza/firma apropiada a cada destino; definir canales y alcance. W-18 sólo con autorización expresa. No confundir CI artefactos con publicación. F-27 si se aprueba evaluación ponderada.
6. J-02 Mainnet: F-14/F-15/F-16 y demás criterios, nunca activar automáticamente. F-12/13/17/18/19/21/22/23/24/25 quedan rastreados; F-26 y J-01/J-03..08/W-12/W-13/W-19 son fases futuras si se aprueban. Un pendiente bloqueado no detiene independientes.

## 6. Matriz de coordinación y límites de responsabilidad
| Dominio | Autoridad / responsable | Contrato y aceptación |
|---|---|---|
| Owner proof/LP1, versiones, autorización, ledger, solvencia, finalización/estado, registros y receipts | Faucet | 6572 r2; servidor decide, UI no concede derechos, cambios incompatibles sólo con aprobación en ambos. |
| Signing, consentimiento, precisión BigInt, PIN/lock, import, journal local, interfaz owner | Wallet | No auto-replay de operación incierta; recuperar GET por ID/hash/receipt; no confundir local con servidor. |
| Moderación/admin, roles, private scopes | Faucet | Admin global independiente; sin credenciales admin en Wallet, no filtrar privados. |
| CORS/TLS/RPC/Phase30 | Operador + Faucet/Wallet según origin | C-04 aceptado, no wildcard ni desactivar seguridad; cambios explícitos plan/backup/rollback. |
| Artefactos, build y release Wallet | Wallet + operador | Flutter pin, firma autorizada, matriz CI actual, checksums; tag/manual semántica preservada. |
| Build, staging y pruebas integrales Faucet | Faucet + operador | 17 ejecutables identificados, guard canónico, inventario normal/race estricto, verificación previa a acta. |
| Custodia, segunda VPS, independencia y Mainnet | Operador + ambos | F-14/15/16, J-02 independientes del cierre funcional; no operaciones no autorizadas. |

## 7. Protocolo de continuidad (obligatorio en cada corte)
- Leer reglas activas del repo, este registro y handoff local, documento normativo F-RC, fuentes aplicables y ZIP completos últimos. Verificar SHA/manifest y contrato r2. Consultar otro repo por hash/versión, no mezclar árboles.
- En cada sesión declarar ID(s) objetivo, estado inicial, alcance y evidencia. Si no hay fuente o hubo edición fuera de base, registrar bloqueo; no fabricar ni inferir. No ampliar alcance sin autorización.
- Iteraciones internas reales: reproducir/leer, implementar si procede, pruebas focales, corregir, auditar, repetir hasta cubrir alcance. Mantener dif. incremental acumulativa, preimágenes y verificador; nunca cambiar tests para ocultar error. No nuevo corte del otro repo por obligación si no necesita intervención.
- Registrar cambio de estado por ID, fecha, versión/hash, fuente/log, clase evidencia y límites. Añadir decisión al registro; mantener historia, IDs y porcentajes. Copiar exactamente el registro a ambos repos cuando se coordine un siguiente corte; si sólo uno evoluciona, anotar revisión de la contraparte pendiente y reconciliar antes de acta conjunta. No alterar contrato por sincronizar docs. No depender de memoria/chat.
- Cierre: manifest + ZIP SHA, tests realmente ejecutados/omitidos y motivo, diff exacto, nuevos bloqueos, pendientes y próximos comandos, X.5 histórico con método, y acta operador antes de despliegue/publicación. No enviar operaciones económicas comprometidas de nuevo, ni secretos, PIN, seed, proofs, keys, bearer, logs/DB privados. Para recuperar una operación incierta, leer primero; cualquier mutación adicional exige autorización.
- Nuevo chat: entregar base(s) verificadas, revisión del registro, handoff local, resultados posteriores aprobados y pedido de ID(s) concretos. Si el crédito/entorno se agota, reanudar desde ZIP aplicado, no desde suposiciones ni temporales.

## 8. Registro de decisiones (append-only)
- 16/12/2026, F-RC: terminar producto TESTNET para terceros antes de endurecimiento indefinido; P0/P1 bloquean, P2/P3 difieren.
- 17/12/2026, F-HIST/W-WEB: RC12 52/52, despliegue 6574 y CORS 44/44 informados; no repetir piloto, distinguir transporte de negocio.
- 19/12/2026, W-FUNC/W-RC: RC4 Wallet aceptado con W-01/W-02 diferidos, iOS ya diferido; no repetir transferencias.
- 19/12/2026, W-SIGN: MSIX autofirmado aceptado por atestación del operador para TESTNET, trust FAIL conservado; no aprobación pública.
- 19/12/2026, W-LIN: 26.5 Linux cierre controlado CI/DEB/TAR.GZ/WSL; distribución general y firmas nuevas no certificadas.
- 19/12/2026, solicitud actual: consolidación documental 6575/26.5.2, sin código funcional, sin reapertura ni nuevos tags. Revisiones futuras preservan esta entrada.
