# Auditoría estática — Corte6488.21

**Base:** ZIP acumulado real 6429-6488.20 del operador. El APP compiló 16 binarios en DEV y en VPS efectuó confirmación E2E de 1 SCAV con 6488.20. El último corte 6488.20 quedó omitido en `phasex-impl26-static-implementation-audit.md`; se incorporó el hecho real y el presente corte de modo append-only.

**Cambios de este corte:** herramienta Python stdlib READ-ONLY de aceptación SQLite/RPC/API de un pago que ya existe, y regresiones aisladas con SQLite temporal/lecturas RPC simuladas; documentación de continuidad que elimina el `sent` obsoleto. Sin cambios en Go, SQL DDL, migraciones, signing, sender, worker, watcher, backup/migrador ni configuración de VPS. No se ejecutan envíos ni tests integrales.

**Seguridad:** SQLite abierto con URI `mode=ro`, conexión `query_only=ON`; sentencias únicamente SELECT, no usa RPC de transferencia; HTTP solamente GET para estado/config; RPC métodos de lectura. Rechaza divergencia de hash, bloque, remitente, destino, monto, status, profundidad, journal de claim y cuarentenas. No admite HTTP público plano; HTTP RPC privado solo con opt-in explícito. Nunca copiar claves privadas ni pasar URL RPC con credenciales en argumentos.

**Pruebas reales:** Python `test-verify-scavium-faucet-confirmed-e2e.py` dos pasadas PASS, 11 casos en cada una. Intento focal Go con cache offline fría no terminó antes del timeout, NO se marca PASS. No se corrió la nueva herramienta contra VPS/chain real ni se debe declarar dicho resultado antes de la salida del operador.

**Pendientes**: PX5.2 flujo nominal E2E validado, matriz API/Web aún por cerrar formalmente; PX5.4 recuperación idempotente/reinicio y sin repago, PX6.1 finality/reorg y restantes PX1/PX5.1/PX5.3/PX5.5/seguridad transversal. 82% histórico/18% pendiente sin recálculo. No declarar cierre general por el hecho de añadir un verificador.

**Decisión:** entregar 6488.21 como delta auditable aplicable sobre 6488.20; NO hace falta desplegar un nuevo binario del Faucet. Mantener continuidad lista para nuevo chat.
