# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA Corte6129

**Ultima base APLICADA confirmada: 5994. Ultimo ZIP generado 5995-6129 SIN confirmacion de aplicacion. Proxima iteracion 6130.** Si 6129 se aplica: iniciar 6130-N; si no: seguir 5995-N. No reescribir auditoria historica ni perder documentos de cortes anteriores.

## Pendientes autonomos concretos

1. Auditar toda la cobertura de `ALTER TABLE ... ADD COLUMN` parcialmente preinstalado, especialmente constraints CHECK y DEFAULT sintacticamente equivalentes; mejorar comprobaciones donde haya RED reproducible. No transformar el reparador en conversor indiscriminado de esquemas legacy.
2. Revisar la integridad de las migraciones por checksum/DDL esperado y determinar compatibilidad historica antes de imponer un protocolo de hashes; deteccion de trigger ausente 096-101 es solo presencia y no protege ante DDL malicioso con mismo nombre.
3. Ejercitar upgrade concurrente de esquemas con el nuevo parser y reparacion sobre datos sinteticos de alto volumen, sin ejecutar SQLite integral ni race general. Probar cancelaciones/rollback focales.
4. Continuar auditoria de recovery journal/claim control/reconciliation y de proof-IP/XFF canonico/IPv6 legacy (synthetic EXPLAIN), con RED antes de intervenir.
5. Revisar RPC inspector/receipt/finality/reorg con fallos simulados; definir evidencia para pruebas sobre EVM real SIN declarar esas pruebas realizadas.

## Bloqueos externos

PX1: base SQLite real con backup/restore y upgrade 069-101; PX5.1 despliegue firewall/proxy/XFF/roles; PX5.2 Wallet Flutter Web/Android, captcha/proof-IP y E2E; PX5.3 custodia Ed25519 real; PX5.4/PX6.1 RPC/chain EVM real; PX5.5 SQLite integral concluyente, race general y E2E largos DIFERIDOS por acuerdo. Falta prueba final con hardware real. No solicitar suites largas ahora.

Global historico 82% / 18% (+0pp). X.5 y avance funcional granular sin denominador ponderado. Ningun hito general 100% cerrado. Recomendacion de aplicacion: ver HANDOFF y validaciones Corte6129; aplicar solamente el acumulativo actual sobre 5994 y tomar respaldo previo por migraciones 074-101.
