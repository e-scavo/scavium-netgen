# SCAVIUM Faucet — Implementación 26 / PhaseX — corte 6570

Base exacta: `scavium-netgen-phaseX.impl26.iter6569.7.implementado(1).zip`, SHA256 `57b22f0fdf2055a989b7e5d1a0ebb19567a01aba358a634723a087c480f82a35`. Verificador previo 6569.7 PASS. No se deshacen sus cambios ni se sustituye por 6569.2. Corte nuevo de producción, no otro subcorte de tests. No se hicieron operaciones remotas.

## Incidente y nivel de certeza

Wallet impl24.1.1 informó 2026-12-13 21:12:29 UTC, request `e30dbc89a3d5d7c6faf92d05e760a80b`, HTTP 503 `token_registration_unavailable` tras challenge 201. ID `sctest-provisional-1`, contrato existente `0x5bD9C106c62c47c19B61613E03E38AB952ef765e`, owner `0x22D35D752A4204CC58E3FA93E944A8cceD35c310`, chain 1987374788. Según evidencia del operador, registro/token/publicación/auditoría inexistentes y challenge sin consumir. No consta el error interno histórico. Se reproducen dos defectos concretos; no se presume identidad causal del 503 real con el error de laboratorio.

1. Ambos escritores firmados usaban `SELECT` antes de `UPDATE` en transacción SQLite diferida. El reproducer HTTP contra Store real con dos conexiones y escritor WAL retenido devuelve el mismo 503 para ambas ramas, y el challenge/registro/token/publicación permanecen sin cambios. El reproducer directo obtiene SQLite primary=5, extended=5. La reserva de escritura por `UPDATE RETURNING` evita el upgrade de lectura; si el escritor competidor no libera dentro del presupuesto, debe seguir fallando cerrado. Revalidación cronológica tras adquirir escritura y antes del commit; rollback integral en caso de cualquier fallo. No se amplió `busy_timeout` ni se rebajó `synchronous` de producción.
2. `app.NewWithLogger` solo conectaba el lector si `senderBundle.chainClient` implementaba `AuthorityReader`. El adaptador real `*chain.Client` carecía de `CodeAt` y `StorageAt`; prueba de compilación de la interfaz falla sobre el código previo. Autoapprove efectivo en env no bastaba, y la rama podía caer a manual. Se implementan lecturas de código/slots a altura explícita y comprobación estática de interfaz. Mock JSON-RPC local verifica registro aprobado con ese adaptador, incluyendo hash canónico publicado. También se hace efectivo el binding preexistente de autoridad administrativa del mismo cliente, bajo sus controles ya existentes; no hay autorización administrativa nueva.

## Alcance

Auditoría por etapa con vocabulario cerrado, clases y códigos SQLite numéricos, correlación request ID y resultado del escritor. No se registran secretos o errores internos en claro. No se altera el error público ni el POST 202. El listado firmado de registros propios añade tipo, decimales, importe y presupuesto para cotejar intención. Se conserva rechazo de pending y se protege el conflicto con aprobación concurrente dentro de la reserva de escritura. Se prueba recuperación de commit después de respuesta perdida y reapertura SQLite. No se añade replay POST ni `request_key` obligatorio; ausencia de lectura no autoriza reenvío. No se introduce unicidad nueva de contrato bajo IDs distintos; comprobación operativa global por ID y dirección necesaria.

No se modifica esquema/migraciones, `go.mod`, `go.sum`, reglas de CAPTCHA, firma, autoridad, canonicalidad ni financiación. No se intervienen los tests históricos de 6569.7. El backend se conserva con distribución deshabilitada para nuevas publicaciones provisionales. X.5: 82%/18% referencia histórica, sin recálculo. Incidente previo SCTEST1 ya cerrado, no tocar.

## Aplicar DEV

Extraer incremental desde padre del repo. Ejecutar verificador 6570, runner focal 6570 dos veces (por defecto), `make clean && make build` en DEV. El runner compila cada paquete con presupuesto independiente 600s, y cada test principal con sus subtests tiene 600s; no hay suite integral. El inventario sellado incluye regresiones de registro, prueba, autoridad, publicación y conciliación. Los tiempos se pueden ampliar sin modificar las fuentes. Los tests del verificador realizan copias reales, sin hardlinks, reconstruyendo 6569.7 y la cadena previa. El log de cierre externo valida el ZIP exacto en extracción limpia.

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
 set -e
 python3 scripts/impl26/verify_impl26_delivery_6570.py --check-cut-6570
 GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=600s FOCUSED_PASSES=2 bash scripts/check-impl26-functional-6570.sh
 make clean
 make build
) 2>&1 | tee /tmp/scavium-impl26-6570-dev.log
rc=${PIPESTATUS[0]}; echo "Resultado final 6570: $rc"
```

DEV del operador Go 1.24.13 pendiente. Validaciones locales Go 1.23.2 con dependencias offline. Revisar log interno de ciclos y log externo limpio. No se declara aceptación TESTNET ni causa histórica exacta del 503 a partir de pruebas locales.

## Coordinación

Ver `SCAVIUM_Faucet_Impl26_WALLET_REGISTRATION_Corte6570.md`. Antes de desplegar esperar aceptación DEV, luego Phase30 habitual y startup binding de producción. No reenviar el registro hasta comprobar la ausencia global por ID/contrato y autorizar explícitamente la única operación con proof nuevo. No desplegar contrato otra vez, no transferir, no reclamar, no modificar SQLite ni tocar SCTEST1. Mantener el journal original y compatibilidad impl24.1.1.
