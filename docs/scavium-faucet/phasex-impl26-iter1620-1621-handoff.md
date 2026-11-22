# SCAVIUM Faucet PhaseX — implementación 26, iteraciones 1620–1621

Base: ZIP completo 1619 con prompts proporcionado por el usuario. Este diferencial no incluye dependencias.

## Cambios
- 1620: revisión administrativa de registros de tokens: preservar segmentos vacíos iniciales de URL; normalizar como máximo una barra final. Evita interpretar `//abc/review` como `abc/review`. Regresión `TestRegistrationReviewPath1620`.
- 1621: despacho administrativo de campañas: misma protección de identificadores. Regresión `TestAdminCampaignPath1621`.

## Verificación local
- Go 1.23.2: confirmado.
- Archivo offline de dependencias: extraído; `go mod download` PASS con GOPROXY local.
- `go test -count=1 ./cmd/scavium-faucet/internal/httpapi`: PASS después de ambas modificaciones.
- Comando conjunto de race y verificadores de inventario/evidencia: INTERRUMPIDO por timeout del entorno; NO atribuir PASS.
- Suite global normal/race y aceptación 1576: NO EJECUTADO sobre este diferencial.

## Pendientes
- Auditoría y cierre de 11 contratos sin testigo individual; no confundir testigo offline con certificación integral.
- Revisar otras rutas de owner campaigns y consistencia HTTP bajo servicio ausente, sin introducir cambios no probados.
- Reconciliación, fencing, journal, finality/reorg y autoridad on-chain; pruebas EVM/Wallet/navegador reales diferidas.
- Mantener estimación histórica 82%/18% hasta auditoría funcional completa.

Aplicación: diferencial respecto al ZIP 1619 recibido; no incluye archivos inalterados. No se ha aplicado al entorno del usuario.
