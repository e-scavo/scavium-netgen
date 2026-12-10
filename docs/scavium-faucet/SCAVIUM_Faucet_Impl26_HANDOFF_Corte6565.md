# SCAVIUM Faucet — Implementación 26 / PhaseX — Handoff 6565

Fecha: 2026-12-10. Base única: `scavium-netgen-phaseX.impl26.iter6564.1.implementado.zip`, ZIP completo efectivamente aplicado por el operador. Su SHA256 es `65091cb367b50153fd6ac158e4045c7096bf7c44cc4f165c059fc76a71f18b67`.

## Estado operativo que este corte debe conservar

- DEV de entrada: 6564.1; TESTNET: binario funcional 6564. Crear este incremental no actualiza automáticamente TESTNET.
- Wallet Phase10 impl21.2 aceptada según el operador: Flutter Analyze sin incidencias, 141/141 pruebas focalizadas y 28/28 con sender deshabilitado. Es evidencia aportada, no una ejecución Flutter realizada en 6565.
- SCTEST1 ya existe, está registrado, aprobado y publicado. La campaña es `sctest1-pilot-1`, propietario `0x22D35D752A4204CC58E3FA93E944A8cceD35c310`, presupuesto lógico `2000000000000000000`, estado deshabilitado. No recrear estos recursos.
- **Los 2 SCTEST1 ya se transfirieron** al distribuidor. Están pendientes de acreditación mediante el flujo normal. Los rótulos históricos «sin transferencias» describen cortes anteriores y no el estado operativo presente.
- Hash original que debe conservar Wallet: `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122`.
- No se autoriza en este trabajo otra transferencia, acreditación automática o manual, activación, reclamo, cambio directo de SQLite ni operación Mainnet. Tampoco se ejecuta un despliegue remoto en este correctivo DEV.

## Incidencia que motiva la corrección

El POST de acreditación de la transferencia original devolvió HTTP 422 `funding_deposit_invalid`, request ID `db5ebee4d35ad0781a37168dad8d6061`, a las `2026-12-10T19:35:15Z`.

El operador aportó resultados independientes coincidentes en R01 y R02: bloque 9195186, receipt exitoso, transaction hash e identidad del firmante correctos, Chain ID 1987374788 y 380 confirmaciones observadas frente a una requerida. El hash publicado por RPC y el receipt coinciden en `0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8`; el hash genérico calculado por go-ethereum fue `0xe668d258dca4431e882716cd74b0bdf8864880bf8a6c4ae7de77e1aa973c468e`.

El código financiero 6564.1 comparaba `Header.Hash()` con `receipt.BlockHash`, reintroduciendo una incompatibilidad conocida con Besu/QBFT. La política de depósito no era una excepción a esa comparación y no podía corregirla desde Wallet.

## Alcance de implementación 6565

1. Identidad canónica publicada como capacidad compartida de lectura en `internal/canonicalrpc`, reutilizada por Faucet y por los caminos de recuperación intervenidos. Ningún hash genérico sustituye a un hash publicado ausente.
2. Verificación de depósitos ERC-20 y SCV con identidad de cabecera y hash publicado, preservando checks de red, transacción, owner, contrato, destinatario, importe, receipt exitoso, confirmaciones y unicidad. Las relecturas cubren cambios durante la ventana de verificación.
3. Auditoría transversal y guardia arquitectónica permanente que impide utilizar el hash genérico como identidad canónica en los caminos productivos auditados. Los usos legítimos y los fixtures se clasifican por separado.
4. Diagnóstico interno de rechazos correlacionado con request ID, con etiquetas acotadas de etapa/motivo y sin pruebas de propietario, datos de transacción, direcciones, query strings, URLs RPC o errores crudos.
5. Pruebas focalizadas y regresión basada en la evidencia suministrada. Los datos operativos observados se distinguen de transacciones/cabeceras sintéticas utilizadas para ejecutar pruebas offline.
6. Contrato público 6564 compatible, sin nuevas migraciones de SQLite ni cambios al repositorio Flutter.

El detalle comprobado de implementación y resultados efectivos está en la auditoría append-only y `SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6565.log`. La ejecución de pruebas locales no equivale a acreditación operativa del depósito real.

## Entrega e integridad

- Runner: `GO_TEST_TIMEOUT=180s bash scripts/check-impl26-functional-6565.sh`; dos pasadas por defecto. Ajustar el entorno, nunca editar un archivo sellado.
- Verificador: `python3 scripts/impl26/verify_impl26_delivery_6565.py --check-cut-6565`.
- SHA actuales estrictos, preimágenes archivadas, manifiesto 6564.1 inalterado y prefijo de auditoría preservado.
- Reconstrucción histórica con copias independientes. Sin hardlinks, incluso cuando `/tmp`, `/dev/shm` y el repositorio están en dispositivos distintos.
- Entrega de un único ZIP incremental acumulativo, aplicado y comprobado sobre una extracción limpia del ZIP completo del operador.

## Siguiente paso

Validar DEV y después solicitar el despliegue supervisado Phase30. Tras desplegar y verificar el binario corregido, autorizar expresamente un reintento normal de acreditación del **mismo hash original**, utilizando un challenge nuevo y una política vigente. No retransmitir la transferencia. La activación y los reclamos siguen siendo pasos posteriores separados.

Ver `SCAVIUM_Faucet_Impl26_WALLET_CANONICALITY_Corte6565.md` para el contrato y `SCAVIUM_Faucet_Impl26_X5_Corte6565.md` para el estado de hitos. Global histórico 82% completado / 18% pendiente; sin nuevo porcentaje ponderado ni cierre de aceptación financiera hasta observar la acreditación real.
