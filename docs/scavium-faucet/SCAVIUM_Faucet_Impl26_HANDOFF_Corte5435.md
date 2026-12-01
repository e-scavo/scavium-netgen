# SCAVIUM Faucet — Impl26 — HANDOFF corte 5435

**Última base aplicada 5225; ZIP acumulativo PENDIENTE 5226–5435. NO APLICAR. Próxima iteración 5436.**

5430: `iputil` rechaza claves XFF/X-Real-IP duplicadas aunque el mapa HTTP contenga variantes con distinto uso de mayúsculas. 5431: `admin.RoleAuthMiddleware` rechaza autorización duplicada en variantes de clave del mapa. 5432: integración real de router HTTP, PASS. 5433: fixture histórico `TestTokenAuthMiddlewarePasses` cambió de `/` a recurso administrativo registrado (restricción ya existente). 5434: suite completa `iputil/admin` PASS x2; HTTP focal PASS x3; `go vet` PASS. 5435: auditoría append-only, manifiesto y ZIP verificados.

PX5.1 todavía requiere validar topología real del proxy y permisos del despliegue. PX5.3 custodia externa, rotación y aceptación; PX5.4 EVM externo; PX6.1 reorg/finality E2E; PX5.2 Flutter; PX1 aceptación; PX5.5 SQLite integral/race del usuario y ~46 E2E históricos. Fallback intacto y revocación ordinaria de tokens verificados prohibida. Global histórico 82%/18%; X.5 sin ponderación.
