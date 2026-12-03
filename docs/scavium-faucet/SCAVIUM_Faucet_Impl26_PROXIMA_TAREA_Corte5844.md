# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5844

**Ultima base APLICADA: 5822. Ultimo acumulativo GENERADO: `scavium-netgen-phaseX.impl26.iter5823-5844.zip` NO aplicado. Proxima iteracion: 5845.** Aun no entregar un paquete 5845 aislado: acumular respecto de la base aplicada 5822.

## Pendientes tecnicos concretos ordenados

1. **Owner Wallet:** ampliar cobertura de recuperacion de respuesta postcommit y errores HTTP ante cambio de propietario, token y receipt keyed, verificando rollback/no consumo. Reforzar contrato de wrappers externos: ambos extremos opacos impiden demostrar emparejamiento; no dar garantia implicita a esos adaptadores ni introducir reflexion insegura. El contrato de `RunOwnerCampaignWalletMutation` requiere callback con `txCtx` y el mismo `Store` (guardias nuevas 5837/5840).
2. **Claims/reconciliacion/finality local:** revisar nuevos casos de claims firmados, cierres canonical, reorg y fences sin depender de RPC; focalizar tests, no ejecutar suites integrales ni usar filtros que provoquen compilacion de cientos de archivos *_test.go.
3. **Validaciones externas:** Flutter Wallet web/android, captcha/riesgo/proof-IP/E2E, proxy/firewall/XFF/roles, Ed25519 custodio/rotacion/independencia, RPC EVM externo y finality/reorg; migracion 069 con datos reales. Si no estan disponibles, continuar otros pendientes.
4. **Integridad:** diferencias historicas del 5822 (28 rutas ausentes, 10 hashes) no equivalen a corrupcion nueva: los 27 logs fueron identificados por el usuario como afectados por .gitignore; 069 ya incluida. Reconciliar formato (`gofmt`) vs bytes cuando se disponga de los originales, no realizar restauraciones especulativas.

## Regla de validacion y avance

Solo pruebas puntuales, compilacion y vet. **Diferir SQLite integral concluyente, race general y E2E prolongados** al usuario. Focales nuevos 5837, 5840, 5841, 5842 -count=5 PASS; vet seis paquetes y build PASS; intentos de compilacion completa de tests historicos terminaron por timeout, no concluyentes. Cero hitos generales cerrados; **82% implementado/18% pendiente** (+0pp), X.5 sin ponderacion. Continuar con numeracion 5845 en adelante y auditoria estrictamente append-only. Recomendacion actual: **NO APLICAR TODAVIA**.
