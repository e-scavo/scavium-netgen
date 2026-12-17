# Entrega incremental — SCAVIUM Faucet Impl26 / PhaseX / 6574

Base obligatoria: scavium-netgen-phaseX.impl26.iter6573.implementado(1).zip SHA256 4000c5dcc81d30ddab6b12407b7110b83c2dcf6e7625c8f6bd4f8ec22ccddf90, aplicada DEV y TESTNET por operador. Wallet impl26.1 separada, verificada por entrega y analyze; no cambio de código Wallet. Contrato 6572 r2 congelado, mismo SHA en ambos repositorios. No aplicar sobre 6572.1, ni modificar a mano el audit anterior.

## Ciclos reales del corte
1. Lectura íntegra de documento RC estable y nuevo handoff, contraste 52/52 y exit 0 del log, recuperación de script y log local complementarios, revisión de historiales de roles/Wallet y verificación 6573 PASS. Preservación exacta de hechos aceptados; no ejecutar el verificador histórico ni repetir sus operaciones.
2. Detección RC3-WEB-01 P1 por contraste de Wallet PUT vs CORS 6573. Reproductor rojo: cuatro casos (campaña/metadatos token × dos aliases) no anunciaban PUT. Correctivo único en cors.go: se añade PUT sólo para rutas válidas de edición owner, no admin/claim/subrutas/colecciones/registro/paths escapadas. Sin cambios autorización, scopes, firmas, contabilidad, schema, dependencias, worker, ngnix, ambiente ni contrato.
3. Revisión y pruebas HTTP reales sobre SQLite aislada: LP1 create/edit y receipt sin replay; origen incorrecto 403 antes de consumir firma, metadata PUT firmado sin habilitar. Roles admin GET autorizado, viewer/operator 403, anónimo e inválido 401, antes/después igual. Doble pasada 6573 + 6574 focal; matriz 5418 306 negativas/33 rutas/3 roles por pasada; 30 top-level Go + 101 subtests por pasada, 3 Python por pasada, fixtures JS originales. No skips. Prueba Python de inventario exacto 22 checks live (simulados localmente) y 4 fallos de seguridad.
4. RC3/RC4: verificadores Wallet y Dart analyze limpios, pub offline; Flutter test fresco se intentó pero SDK incompleto/actualización de packages bloqueada (timeout), no contar resultado como PASS. Aceptación previa 267 PASS preservada. Linux/Android/Web build/smoke requieren tooling y operador. Build Faucet completo 17 ejecutables Go 1.23.2, reintento con -buildvcs=false porque ZIP sin Git (sin cambio fuente/deps); staging identificado y runbook.
5. Auditoría append-only, verificador de delta exacto y proyección sombra del 6573, integridad de preimágenes y evidencia nueva; no modificar sellos previos.

## Aplicación
SHA externo; desplegar ZIP parcial sobre base 6573 conservando prefijo scavium-netgen/. A continuación:
```bash
python3 -B scripts/impl26/verify_impl26_delivery_6574.py --check-cut-6574
set -o pipefail
FOCUSED_PASSES=2 GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6574.sh 2>&1 | tee /tmp/scavium-impl26-6574-dev.log
resultado=${PIPESTATUS[0]}
printf 'Resultado focal: %s\n' "$resultado"
```
Si PASS, compilar y coordinar despliegue Phase30 porque existe cambio Go productivo. No ejecutar automáticamente despliegue o cambios ENV/proxy. Luego script read-only CORS (origin Wallet exacto real) y sesión controlada separada de fixture/RC3. Consultar RC_RUNBOOK y RC_MATRIZ. No generar nuevo ZIP Wallet sin defecto P0/P1 propio.

No se ejecutaron integrales/race ni escrituras remotas. Evidencia TESTNET 52/52 es del operador, no resultado de este runner. RC externo no certificado. Informe X.5 82/18 histórico y backlog RC12 diferido.
