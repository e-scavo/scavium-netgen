# SCAVIUM Faucet — Implementación 26 — PRÓXIMA TAREA Corte6200

**Base aplicada confirmada: 6143; último generado acumulativo: 6144–6200 (no confirmado aplicado); próxima iteración: 6201.** Conservar cambios del corte 6188 y previos; no renumerar. Si usuario confirma aplicación de 6200, siguiente ZIP 6201–N desde 6200; si no 6144–N sobre ZIP completo 6143. Conservar cronología de auditoría byte a byte; docs de continuidad con nombres originales en cada corte.

## Próximos pendientes autónomos

1. **Journal, reconciliación y cancelaciones**: revisar nuevos casos límite de commit/timeout/cancelación y recuperación parcial con tests RED/GREEN focalizados; ACK 2272/2273/2437/2438/2440/2450 seleccionados PASS x2 en 6197, no equivalen a suite integral.
2. **IP y antifraude**: `--preview` ya informa aliases/invalid sin tocar DB; pendiente ejecutar preflight, preview, respaldo y backfill opt-in en copia controlada y redactar evidencia de los resultados; falta tratamiento operativo de valores no-IP e invalidación forense explícita. Evitar autorizar escrituras automáticamente.
3. **Drift/migraciones SQLite**: revisar defaults compuestos y equivalencia de constraints no cubiertos, preservando compatibilidad histórica y fail-closed. No modificar SQL embebido 001–101.
4. **RPC/reorg/finality**: fallos simulados bien tipados de transporte, canonical receipt, reorg/finality; faltan pruebas RPC reales.
5. **Proxy/XFF/Proof-IP**: confianza de proxies, IPv6 legacy, formatos de adaptadores, roles, y verificación sobre despliegue real.

## Bloqueos externos y pruebas diferidas

PX1 upgrade DB real 069–101/backup/restore/rollback; PX5.1 proxy/firewall/XFF/roles reales; PX5.2 Flutter/captcha/proof-IP/adapters y E2E; PX5.3 custodia/Ed25519 independiente, rotación y hardware; PX5.4/PX6.1 RPC EVM/reorg/finality real; PX5.5 SQLite integral concluyente, suite general, race general y E2E largos diferidos por acuerdo. Transversal contención multiproceso sostenida y journal/lineage. No declarar 100% ningún hito general. Histórico global 82%/18%; X.5 sin pesos auditados.

**Recomendación del corte: APLICAR** ZIP acumulativo 6144–6200 directamente sobre 6143 con backup previo; no iniciar backfill sin ventana y respaldo. No solicitar pruebas integrales ahora. Ver auditoría y guía MANTENIMIENTO_IP_Corte6200.
