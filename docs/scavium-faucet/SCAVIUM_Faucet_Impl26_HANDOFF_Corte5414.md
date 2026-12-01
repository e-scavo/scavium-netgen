# SCAVIUM Faucet — Impl26 — HANDOFF corte 5414

**Base aplicada 5225; ZIP acumulativo PENDIENTE 5226–5414. NO APLICAR. Próxima iteración 5415.**

5410: endpoint de revocación extraordinaria rechaza duplicados JSON diferenciados sólo por mayúsculas/minúsculas, previniendo desajustes entre revisión humana y decodificación Go. 5411: rechazo explícito de nombres JSON no ASCII/control; integración HTTP con aprobación Ed25519 legítima verifica HTTP 400 y cero invocaciones al store durable. 5412/5413: pruebas focales HTTP (incluida revocación válida y replay), SQLite extraordinarias y go vet PASS, sin ejecutar SQLite integral ni race general. 5414: auditoría append-only, tres documentos y manifiesto ZIP.

PX5.3 requiere aceptación desplegada, custodia/rotación real de claves y aprobación externa; PX5.1 matriz y proxies; PX5.4 RPC EVM externo/despliegue; PX6.1 finality/reorg E2E; PX5.2 Flutter; PX1 snapshots; PX5.5 integrales/race diferidas (usuario), ~46 E2E externos. Fallback intacto, revocación ordinaria verificada prohibida. Global histórico 82%/18%, X.5 indeterminado.
