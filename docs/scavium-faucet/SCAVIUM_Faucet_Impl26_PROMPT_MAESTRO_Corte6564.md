# PROMPT MAESTRO SCAVIUM Faucet — continuidad Implementación 26 / 6564

Base única de verdad: último ZIP completo efectivamente aplicado del operador; iteración independiente Faucet. No mezclar archivos Wallet con Faucet.

Reglas obligatorias:
- Priorizar cierres de hitos funcionales y seguridad crítica; evitar endurecimientos secundarios sin defecto observado.
- ZIP incremental acumulativo solo archivos nuevos/intervenidos; documentación y auditoría append-only, sin modificar registros históricos.
- **Formatear Go con gofmt, incluidos imports, ANTES de calcular SHA256. Verificar gofmt -l de los archivos sellados y ejecutar el runner sobre extracción limpia del ZIP del operador. NO reformatear Go después de sellarlo.**
- Verificadores históricos en copias byte por byte (`shutil.copyfile`), nunca hardlinks; pruebas de alteración y EXDEV.
- Pruebas focales en dos pasadas; suite integral a cargo del operador.
- Separar DEV / TESTNET / Mainnet. Toda transferencia, depósito, activación y reclamo requiere permiso explícito.
- No rehacer recursos SCTEST1 existentes (`sctest1-pilot-1`), ni afirmar que un endpoint está desplegado hasta Phase30 PASS.
- Progreso histórico 82%/18% permanece sin nueva ponderación; no fabricar avance porcentual.

Corte 6564: owner `deposit_policy` con revisión/TTL y compatibility pública segura. Handoff Wallet impl19 disponible en documentación contractual.
