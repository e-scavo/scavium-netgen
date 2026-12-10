# SCAVIUM Faucet — Implementación 26 / PhaseX — Protocolo vigente, corte 6565

Fecha: 2026-12-10. Mantener la numeración Faucet independiente de Wallet. La fuente de verdad de este correctivo es el ZIP completo aplicado 6564.1; ninguna reconstrucción desde incrementales sustituye sus bytes reales.

## Objetivo inmediato

Cerrar el rechazo financiero Besu/QBFT de la transferencia SCTEST1 original. El incidente está documentado en `SCAVIUM_Faucet_Impl26_HANDOFF_Corte6565.md`. Wallet impl21.2 ya transfirió 2 SCTEST1: **no transferir de nuevo**. TX original `0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122`, campaña `sctest1-pilot-1`, red 1987374788.

El hash de bloque canónico utilizado para acreditar, conciliar, recuperar y comprobar finalidad debe proceder del campo publicado por RPC y estar ligado a la cabecera correcta. El hash genérico de `types.Header` no es una alternativa segura en Besu/QBFT. Fallar cerrado cuando esa identidad no está disponible. Una coincidencia de hash publicado no debe presentarse como prueba independiente de sellos o quorum QBFT.

## Ejecución obligatoria

1. Leer el código efectivo y las reglas del repositorio. Mantener la separación owner Wallet / administración global Faucet.
2. Realizar ciclos reales de implementación, auditoría, pruebas focalizadas y corrección. Documentar cuáles se ejecutaron y qué riesgos resolvieron.
3. Revisar los caminos productivos de canonicalidad y ejecutar la guardia `scripts/impl26/canonicalguard`; no añadir excepciones generales o basadas solo en nombres de variables para permitir llamadas nuevas a `Header.Hash()`.
4. Mantener firmas, challenges de un solo uso, identidad, contrato, destinatario, importe, receipt, confirmaciones, unicidad y transacción SQLite. No sustituir fallos RPC por saldo cero, evidencia aceptada o hash genérico.
5. Mantener el contrato de `SCAVIUM_Faucet_Impl26_WALLET_IMPL19_API_Corte6564.md`; documentar 6565 mediante adenda. Diagnósticos detallados únicamente en logs internos sanitizados, correlacionados con request ID.
6. Mantener evidencia observada separada de fixture sintético. No afirmar que un test offline reprodujo la firma o la cabecera completas reales si esos bytes no fueron aportados.
7. Priorizar pruebas focalizadas. Suites integrales y race generales continúan a criterio del operador; no ejecutarlas por rutina.

## Sellado y prevención de la regresión de entrega

- Finalizar Go **e imports** antes de generar hashes. Asegurar que la organización de imports esperada por el editor no modifica los bytes entregados.
- `GO_TEST_TIMEOUT=180s` y `FOCUSED_PASSES=2` son valores de entorno, configurables sin editar los scripts sellados.
- Verificadores estrictos con lista cerrada de archivos. No recalcular manifiestos en tiempo de validación, aceptar silenciosamente diferencias o modificar hashes históricos.
- Archivar byte a byte los archivos anteriores intervenidos. Preservar la auditoría completa como prefijo exacto; añadir únicamente la sección nueva.
- Usar `shutil.copyfile` u otra copia independiente byte a byte; nunca `os.link`, hardlinks o árboles de sombra que compartan el inode del original.
- Aplicar el incremental completo sobre una extracción limpia del ZIP base y ejecutar allí runner, negativos, guardia e integridad antes de entregar. Entregar logs efectivos y SHA256 del ZIP.
- Entregar solamente archivos nuevos/intervenidos en un único ZIP acumulativo 6565, con HANDOFF, PROMPT MAESTRO, PROXIMA TAREA, adenda API, auditoría y X.5.

## Estado y permisos operativos

TESTNET sigue binario funcional 6564 hasta un despliegue supervisado posterior. Este correctivo DEV no autoriza acceso de escritura a TESTNET, despliegue remoto, nuevas transferencias, registro automático de depósitos, SQL manual, activación, reclamos ni Mainnet.

Después de DEV PASS, el despliegue autorizado debe seguir el procedimiento Phase30 existente: plan, binario y hashes, respaldo comprobable, rollback y smoke. Después de desplegar, la acreditación exige autorización específica y se hace por la API normal usando el hash ya existente, un challenge nuevo y la política actual. No duplicar contrato, registro, aprobación ni campaña.

## Hitos y reporte

Mantener `SCAVIUM_Faucet_Impl26_X5_Corte6565.md`. Distinguir corrección implementada, validación local, despliegue y aceptación financiera real. Global histórico 82% / 18% sin recálculo hasta disponer de ponderación auditada. No declarar financiación completa solo por corregir el hash o recibir HTTP 201: el SCV para reclamos, la activación y la distribución posterior son hitos distintos. Mantener diferidos los endurecimientos ajenos al bloqueo concreto.
