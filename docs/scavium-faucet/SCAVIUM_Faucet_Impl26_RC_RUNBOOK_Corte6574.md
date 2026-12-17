# Runbook coordinado de RC TESTNET — operador / testers (6574)

No constituye autorización para desplegar o acreditar fondos. Mantener Faucet y Wallet independientes, versión Wallet 26.1 aceptada como base de coordinación, contrato 6572 r2. No repetir operaciones del piloto SCPROV1. No utilizar fondos, claves ni tokens de Mainnet. Las verificaciones live se hacen únicamente en TESTNET con control del operador.

## A. DEV Faucet — aplicar una vez y validar
1. Verificar SHA256 externo del incremental antes de aplicar sobre 6573; conservar copia del árbol. El ZIP contiene sólo archivos nuevos/modificados, preimágenes y documentación. Desde la raíz:
   ```bash
   python3 -B scripts/impl26/verify_impl26_delivery_6574.py --check-cut-6574
   set -o pipefail
   FOCUSED_PASSES=2 GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6574.sh 2>&1 | tee /tmp/scavium-impl26-6574-dev.log
   resultado=${PIPESTATUS[0]}
   printf 'Resultado focal: %s\n' "$resultado"
   ```
2. Si PASS, build normal `make clean && make build`. En export ZIP sin Git usar `GOFLAGS=-buildvcs=false make clean build` sólo si Go falla por VCS. No cambiar go.mod/go.sum ni dependencias. Alternativamente, preparar staging identificado para RC4 (17 ejecutables, SHA256SUMS y BUILD-INFO; no publica): `bash scripts/prepare-impl26-testnet-build-6574.sh /tmp/scavium-6574-candidate`. Usar destino nuevo; comprobar `(cd /tmp/scavium-6574-candidate && sha256sum -c SHA256SUMS)`. Metadato Commit es identificador del manifest del delta, no commit Git; no declarar reproducibilidad bit a bit sin mismo toolchain, flags y BUILD_DATE_UTC. El build identificado es candidato de trabajo, no RC externo.
3. Tras DEV PASS y aprobación de despliegue, usar script Phase30 existente con parámetros reales ya revisados; `--plan` primero, respaldos consistentes y rollback; ejecutar sólo en ventana autorizada con `MIGRATION_CONFIRM=yes`, `--execute`. Elegir explícitamente el binario DEV o staging identificado mediante LOCAL_BINARY; registrar SHA de ese mismo binario y salida. Mantener `APPLY_ENV_CANDIDATE=no APPLY_NGINX_CANDIDATE=no` salvo aprobación expresa. El script valida backup SQLite/binario y smoke, restaura ejecutable si falla, no restaura automáticamente SQLite. Guardar logs y verificar systemd/ready. No forzar contención. No reemitir escritura del piloto.
4. Si la Wallet Web se aloja en otro origen, confirmar con el operador el **origin HTTPS exacto real** (esquema, host y puerto si aplica, sin barra final). Sólo ese origin debe estar en las listas existentes `SCAVIUM_FAUCET_CORS_ALLOWED_ORIGINS` y `SCAVIUM_FAUCET_WALLET_ALLOWED_ORIGINS`; nunca wildcard. Comparar configuración Nginx y RPC sin publicar secretos. Si no está autorizado, planificar cambio separado; no asumir ninguna URL de Wallet. Una vez desplegado 6574, desde DEV ejecutar:
   ```bash
   set -o pipefail
   python3 scripts/accept-impl26-rc-web-readonly-6574.py --origin 'https://ORIGEN-WALLET-REAL' 2>&1 | tee /tmp/scavium-6574-web-edge.log
   echo "Resultado: ${PIPESTATUS[0]}"
   ```
   Sustituir literalmente el placeholder, no correrlo tal cual. 22 checks (OPTIONS/GET sólo); si falla, revisar allowlists, TLS y proxy. No usa PUT, firmas, tokens, challenge, datos piloto ni depósitos/reclamos. Verifica transporte, no aceptación de Flutter Web. No repetir el verificador SCPROV1 guardado como evidencia.

## B. RC1/RC2 — única sesión supervisada de huecos reales
Usar recursos de fixture separados de SCPROV1/SCTEST1 con owner autorizado, sin activar distribución ni añadir crédito salvo autorización posterior por escrito del operador para la recarga SCV faltante. No usar credenciales admin en Wallet. Evidencia por cada caso: red, versión, hora UTC, plataforma, estado antes/después, request key y receipt/audit sanitizados; no firmas, mnemonic, private key, invitation code, token bearer o backups en logs compartidos.
- En Wallet, consultar owner list/catálogo; publicar/editar metadatos de un token de fixture, editar nombre/ scope/ presupuesto de borrador deshabilitado. Verificar versionado y receipt de edición; cancelar preview de firma no debe enviar mutación. Reabrir consulta sin replay.
- Sobre borradores privados de fixture: invitación create/disable, max uses, allowlist add/remove, comprobar ausencia de detalles privados en discovery público y de acceso owner ajeno. Mantener distribución deshabilitada; no claim. Validar rechazo de cambio ajeno y estado posterior sólo con casos seguros en fixture.
- Revisar UI admin autenticada e identidad de roles ya aceptada históricamente; roles inferiores no deben tener acceso a hold/publication (la matriz local prueba denegaciones). Leer estado SCPROV1 existente, comparando Wallet lifecycle/catálogo y administración sin mutar: curated/published, sin hold, distribución deshabilitada, resume_required y no permiso campaña. No volver a curar, suspender, liberar, activar, acreditar ni reclamar.
- Si hace falta recarga SCV real adicional para cerrar RC1: únicamente fixture independiente, plan económico específico y aprobación; mantener SCPROV1 intacto. Los otros flujos pueden concluir mientras eso se decide.

## C. RC3 — Wallet build/smoke por plataforma
Desde el repositorio Wallet impl26.1 original, verificar `python3 tool/verify_phase10_impl26_1_contract.py --check-delivery`, `flutter --version` (FVM 3.41.5 / Dart 3.11.3 en base), `flutter pub get`, `flutter analyze` y `flutter test test/features/faucet test/assets_exact_balance_6572_test.dart`. Preservar pubspec.lock y no actualizar SDK por conveniencia. Validar chain ID 1987374788 (0x7674eec4), r01/r02 HTTPS y Faucet URL HTTPS TESTNET (FAUCET_BASE_URL, no Mainnet), wallet proof habilitado; no forzar switches de debug. Para plataforma con tooling listo:
| Plataforma | Build | Instalación y smoke |
|---|---|---|
| Windows | build/tool/build.dart o procedimiento MSIX existente; mismos version/msix_version, firma de release confiable y custodia externa | Verificar hash, firma y publisher antes de instalar. Circuito principal ya aceptado: sólo comprobar instalación/actualización y lectura, sin repetir pagos. No distribuir certificado de desarrollo ni secretos. |
| Linux | `flutter build linux --release` | Instalar dependencias Linux y secret service/keyring real; ejecutar bundle completo (no sólo binario). Lock/unlock, journal seguro, reinicio, read-only recovery, precision string, firma de revisión y cancelación. |
| Android | `flutter build apk --release`; AAB si se decide distribución interna | Android SDK/Gradle/JDK y keystore de distribución revisados, verificar firma y hash. Dispositivo real/ABI, lock/lifecycle, secure storage, reinicio/journal, identidad de red y cancelación sin envío. |
| Web | `flutter build web --release` | Servir bundle íntegro por HTTPS en origin autorizado; no file:// ni desactivar CORS. DevTools: preflight PUT en rutas owner, GET/POST según uso, TLS y RPC CORS. Consultar catálogo/owner fixture, revisión de firma, precisión uint256, cancelación, recuperación tras recarga de página y almacenamiento seguro. Confirmar no secretos en console/URL/log ni reenvío automático. El cambio real de fixture de B puede servir para aceptar el PUT una sola vez. |
| iOS | diferido por decisión | No exige cierre RC. |

Para todas las plataformas: usar wallet dedicada de TESTNET y respaldo cifrado validado antes de actualización/desinstalación; no operar con mnemonic/key reales en capturas. Conservar evidencia de build (exit code, herramienta, artifact SHA), instalación anterior→nueva, arranque, red y smoke. No confundir Flutter VM/widget con plugin nativo real; build no certifica comportamiento dispositivo. Si falla P0/P1, adjuntar evidencia sanitizada y detener ese flujo; P2/P3 al backlog.

## D. RC4 — consolidación y distribución
Solo cuando P0/P1 estén resueltos y listo el conjunto de gates. Ejecutar en DEV operador, con prerequisitos Go, nginx, toolchain de race, tiempo/disco suficientes, sin filtros/skip ni ocultar fail; guardar logs/inventory/summary. El runner estricto existente acepta `--race`:
```bash
python3 scripts/impl26/run_go_integral_6569_7.py --timeout 1800s --package-parallelism 1
python3 scripts/impl26/run_go_integral_6569_7.py --race --timeout 1800s --package-parallelism 1
```
Ejecutar guard canónico `make check-canonicality` y suite Wallet íntegra `flutter test`. Mantener análisis a la versión exacta: warnings históricos intencionales no suprimidos. Si timeout/skip, estado INCOMPLETE; investigar antes del RC.
- Paquete tester: Wallet instaladores firmados autorizados, bundle Linux y Web completo, hash por archivo o archivo empaquetado, versión/fecha, origen, chainId, instrucciones de instalación/actualización y recuperación. No empacar secretos, archivos DB de producción, SDK caches, signed journal, logs sensibles o binarios de otros cortes.
- Respaldo/rollback Faucet: backup consistente y verificado previo, binario anterior y procedimiento Phase30; nunca copiar SQLite activa ni revertir DB automáticamente después de posibles commits. Wallet: respaldo cifrado, verificación restore en entorno de prueba, revisión de almacenamiento seguro por plataforma; no reinstalar sobre única copia de la wallet.
- Soporte: reportar plataforma, release y hash, función, hora UTC, HTTP/status/error_code/request_id si visible, pasos reproducibles y captura sanitizada; no adjuntar claves, proofs, secrets, archivos backup o tokens admin. Si resultado incierto: recuperar por GET receipt/journal antes de cualquier reintento; no intentar duplicar.
- Acta RC final: evidencia RC0–RC4, versiones exactas Faucet/Wallet, manifest y artefactos, build/instalación/smoke por plataforma, integrales/race PASS, sin P0/P1, diferidos explícitos y aceptación del operador. Luego recién se libera a testers. Mainnet, segunda VPS, custodia organizativa y iOS siguen fuera de este alcance.

No hay acción automática sobre infraestructura. Este runbook coordina la próxima sesión del operador, reduciendo rondas y mutaciones.
