# SCAVIUM Faucet — Implementación 26 — Handoff 6568.1

## Estado para continuar

- Base única: ZIP completo 6568 actualizado por el operador, SHA256
  `20c5cd60f096a5b1182756d55ed7012536326758a89141a8256c08df2251d7b1`.
- `make clean && make build`: 17 ejecutables compilados en DEV, según el log
  recibido. No atribuir el fallo informado a la compilación.
- Dos corridas focales abortaron a 180 y 300 s durante migraciones de fixtures.
  La causa demostrada es el presupuesto común de 55 pruebas SQLite y la
  repetición del esquema completo en bases temporales; no un deadlock probado.
- 6568.1 corrige exclusivamente infraestructura de pruebas y documentación.
  Mantiene bytes de backend, migraciones, API, financiación y canonicalidad.

## Siguiente comando del operador

Tras aplicar el incremental sobre 6568:

```bash
cd ~/scavium/scavium-netgen
set -o pipefail
(
  set -e
  GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6568.1.sh
  python3 scripts/impl26/verify_impl26_delivery_6568_1.py --check-cut-6568.1
) 2>&1 | tee /tmp/scavium-impl26-6568.1-dev.log
resultado6568_1=${PIPESTATUS[0]}
printf 'Resultado final 6568.1: %s\n' "$resultado6568_1"
```

Ahora 180 s es el límite de cada prueba principal con sus subtests. La corrida
completa puede superar ese tiempo. El runner conserva 125 funciones originales,
agrega cuatro controles del fixture y ejecuta dos pasadas. Compila cada paquete
una vez y rechaza omisiones, skips, fallos y resultados incompletos.

Aplicación, Git y explicación completa: `SCAVIUM_Faucet_Impl26_ENTREGA_Corte6568.1.md`.

## Pendientes que continúan

La aceptación on-chain del claim
`claim_fc202b4b0f0d453ec3bbbf9781a38add` sigue siendo PASS informado por el
operador. La aceptación contable y la recuperación del resultado HTTP real
siguen pendientes. Usar el handoff **6568** para despliegue y conciliación
oficial del claim existente después de validar DEV.

TX original:
`0x62e0b19a61329dbbbe33ef3145e8639240f08947f16f2ed295d097e73bc006d7`.
No generar otro reclamo, retransmitir, consumir el segundo SCTEST1 ni editar
SQLite manualmente. El correctivo de pruebas no modifica el plan contable ni
autoriza operaciones remotas adicionales. Wallet impl22 mantiene su contrato;
el documento de recuperación 6568 continúa vigente.

Referencia X.5 histórica: 82% / 18%, sin recálculo por este correctivo. Los
pendientes de segunda VPS Faucet y evidencia formal restante conservan su
estado anterior.
