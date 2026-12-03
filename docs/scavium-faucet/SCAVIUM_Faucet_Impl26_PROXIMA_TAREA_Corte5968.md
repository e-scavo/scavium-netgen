# SCAVIUM Faucet - Implementación 26 - PRÓXIMA TAREA corte 5968

**Última base aplicada declarada por el usuario: 5956. Último incremental generado: 5957-5968. Próxima iteración: 5969.** Si el usuario confirma haber aplicado 5968, comenzar el siguiente diferencial en 5969 frente a 5968. Si no lo aplica, acumular desde la base 5956 sin perder ninguna modificación de este corte.

## Siguientes tareas autónomas

1. Auditar replays administrativos restantes y receipts keyed, con invariantes de auditoría única, historia posterior y versiones; RED reproducible antes de modificar producción.
2. Estresar focalmente carrera de `DisableCampaign`/`ConsumeInvitationCode` en varios procesos; verificar que nunca exista redención **posterior** a disable y que un retry no duplique consumo. Un test local 3649 bajo carga previa reprodujo SQLITE_BUSY; 8 repeticiones focales posteriores PASS, aún no equivale a race general.
3. Reexaminar wrappers de proof-IP y capacidades de adaptación sin confiar en cabeceras XFF arbitrarias; mantener atomicidad Wallet/SQLite.
4. Inspeccionar costes de fallback histórico IPv6 con datos sintéticos grandes; perfiles de índices y límites, sin SQLite integral prolongado.
5. Escenarios negativos de inspección RPC/finality/reorg con lectores simulados; conservar `errors.Is` para errores de transporte y distinguirlos del rechazo por identidad de cadena.

## Pendientes externos/no ejecutados

PX1 aceptación histórica y migraciones 069-072 en DB real; PX5.1 red/proxy/firewall/roles reales; PX5.2 Flutter Wallet y riesgo; PX5.3 custodia y aprobación Ed25519; PX5.4/PX6.1 RPC real y canonical finality/reorg; PX5.5 SQLite integral/race general/E2E largos **diferidos al usuario**. Los recibos pre-072 carecen de digest histórico: no inventar reconstrucciones retrospectivas.

Global 82%/18% (+0 pp), X.5 sin valor cuantitativo histórico; ningún nuevo cierre general. Cierre focal de seguridad de claims, errores RPC e invitaciones. **APLICAR** este correctivo frente a 5956 para no mantener fuente sin las protecciones documentadas, dejando suites largas locales pendientes.
