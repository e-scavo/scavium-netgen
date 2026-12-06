# SCAVIUM Faucet — Próxima tarea tras Corte 6541

## Paso inmediato: DEV (sin sudo)
Aplicar diferencial 6539–6541 sobre ZIP completo **6538.1**. Desde raíz del proyecto:

```bash
set -o pipefail
bash scripts/check-impl26-px54-6539-6541.sh 2>&1 | tee /tmp/scavium-impl26-6539-6541-dev.log
echo "Resultado final: ${PIPESTATUS[0]}"
```

El runner ejecuta 2 pasadas de 15 pruebas nuevas/integradas y 12 regresiones por pasada. Sin operaciones en red, producción, pagos o servicio. Pasar log y ZIP completo actualizado si se aplica.

## Continuar aceptación PX5.4, no ejecutar automáticamente
Revisar el documento `SCAVIUM_Faucet_Impl26_ACEPTACION_PX54_Corte6541.md`. **Antes de cualquier comando en VPS**, planificar ventana y comprobar backup existente, roles, estado y recursos. `--plan` del nuevo capturador es de solo lectura y no genera copias. `--execute` sí crea una nueva copia protegida con I/O, aunque nunca escriba SQLite productiva. No copiar bases reales a chat/ZIP.

Dos reclamos `paused` conocidos requieren decisión humana; un registro `REVIEW_REQUIRED` es el resultado esperado hasta esa revisión. El failover real necesita pruebas pre/post independientes, sender, RPC y rollback. No ejecutar failover sin autorización expresa.

## Pendientes paralelos
- PX1: conseguir una copia consistente **histórica anterior** del esquema para ejecutar el rehearsal completo offline.
- PX6.1: configurar 2 operadores RPC realmente independientes y obtener evidencia externa de finality QBFT; sin imprimir URLs privadas.
- PX5.1: custodia segregada en bóveda; PX5.2: añadir SCAVIUM Testnet en MetaMask para prueba de conexión sin pago; PX5.3: custodios/hardware; PX5.5: pruebas integrales/race diferidas.

**Numeración siguiente:** 6542. **Progreso histórico:** 82% / 18%, PX X.5 no ponderado; 0 cierres generales nuevos.
