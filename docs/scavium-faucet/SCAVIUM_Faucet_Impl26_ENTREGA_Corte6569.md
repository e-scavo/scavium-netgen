# Entrega incremental 6569

Base exacta: scavium-netgen-phaseX.impl26.iter6568.1.implementado.zip
SHA256 f520812bec3cd9b33ca32578958076c43097a2754eae18707ceac1e8682d5acb.

Aplicar sobre la carpeta padre de scavium-netgen, luego:

```bash
cd ~/scavium/scavium-netgen
python3 scripts/impl26/verify_impl26_delivery_6569.py --check-cut-6569
set -o pipefail
bash scripts/check-impl26-functional-6569.sh 2>&1 | tee /tmp/scavium-impl26-6569-dev.log
resultado=${PIPESTATUS[0]}
echo "Resultado 6569: $resultado"
```

GO_TEST_TIMEOUT=180s por defecto por paquete focal; FOCUSED_PASSES=2.
En instalaciones lentas ampliar GO_TEST_TIMEOUT o usar el runner individual
del corte anterior para aislar un timeout, no cambiar políticas de producto.
No suite integral. Dos pasadas en entorno offline Go 1.23.2; 126 pruebas
principales y 178 subpruebas PASS. Guardia canónica 295 archivos, 48 paquetes,
0 violaciones. Builds Faucet y accounting-reconcile PASS.
El primer fixture HTTP incompleto fue corregido para usar config.Defaults().
No se ejecutó despliegue. La aceptación Windows impl23 informada corresponde
al backend 6568.1. No equivale a aceptación operativa de 6569.

La migración 115 es aditiva. No aplica conciliación histórica. Preservar el
backup Phase30; para la conciliación 6568 usar primero el procedimiento de
handoff 6568 y plan original aprobado. No repetir depósitos o claims.

## Coordinación Wallet

Leer SCAVIUM_Faucet_Impl26_WALLET_OWNER_CATALOG_Corte6569.md.
Implementar catálogo separado de token distribuible, owner lists, metadata,
invitaciones, allowlist, historial. Mantener el contrato 6568 y 6566, firmas y
journals previos. No asumir el nuevo catálogo disponible hasta validar 6569
en TESTNET. Usar mocks y fixtures durante desarrollo de Wallet.
