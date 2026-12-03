# SCAVIUM Faucet - Implementacion 26 - PROXIMA TAREA corte 5830

**Base APLICADA = 5822, ultimo GENERADO = 5830 NO aplicado, siguiente iteracion 5831.** Siguiente ZIP acumulativo desde 5822: `scavium-netgen-phaseX.impl26.iter5823-N.zip`, hasta que el usuario confirme haber aplicado otro corte. Mantener el ultimo arbol generado como base de nuevas iteraciones, NO volver a las diferencias 5581-N.

## Prioridades ejecutables

1. Profundizar la recuperacion Owner Wallet si se detectan casos omitidos: perdida/cancelacion de respuesta postcommit en HTTP/proxy, idempotencia keyed y seguridad de receipt, version CAS, propiedad transferida y restricciones ante token desactivado; conservar challenge monotonicamente single-use. La ruta SQLite con NUEVO challenge y misma clave/payload ya esta validada focalmente para create/update/disable y ya mapea receipt obsoleto a 409. No implementar replay que reutilice el challenge consumido.
2. Claims/reconciliacion/finality focales sin nodo externo: seguir cerrando fences de errores/reorg y pruebas multiplataforma/modos de almacenamiento sin correr SQLite integral o race general. Tests 1183/1184/1186/1187 y claim address casing/index PASS en corte 5830.
3. Verificar efectos de migracion 069 NOCASE en pruebas y sobre datos reales cuando el usuario valide localmente, sin modificar material historico. Tener presente que en la base original 5822 no estaba el archivo migracion pese a su manifiesto, y que quedan 10 hashes de tests inconsistentes con el ZIP aplicado (ver log). No restaurar versions por adivinacion.
4. Continuar integracion Flutter Wallet/captcha/riesgo/proof-IP, si las fuentes estan disponibles; pruebas externas del proxy/rol/Ed25519 y nodo EVM necesitan entorno y validaciones del usuario, pero no bloquean pasos de codigo independientes.

**Diferir siempre** SQLite integral concluyente, `go test -race` general y E2E prolongados al usuario. Mantener auditoria append-only y tres documentos de continuidad, log focal + manifiesto/ZIP SHA256, comprobar archivos fisicos. No tocar revocacion ordinaria de tokens verificados, fallback estatico, politicas proxy/XFF ni go.mod/go.sum sin evidencia de defecto concreto. **Global historico 82%/18%; X.5 sin ponderacion; 0 cierres de hitos generales nuevos; NO APLICAR TODAVIA.**
