# SCAVIUM Faucet — PROMPT MAESTRO Implementación 26 PhaseX — Corte 6559

Continuar exclusivamente desde ZIP completo DEV 6558 confirmado por el operador más diferencial 6559 **solo cuando el operador confirme que lo aplicó y validó**. La verdad de TESTNET no se infiere de DEV. Evitar regresiones y no reconstruir fuentes desde memorias o estados anteriores.

Prioridad inmediata: estabilizar Wallet owner `GET /api/v1/wallet/campaigns` con evidencia real de 200/503 alternados y código `wallet_proof_unavailable` (8-dic-2026). El correctivo 6559 usa un `UPDATE ... RETURNING` atómico en `ConsumeWalletChallenge` para eliminar el riesgo de upgrade WAL `SQLITE_BUSY_SNAPSHOT`; la causa raíz productiva NO está demostrada. Ejecutar doble pasada de pruebas focales y auditoría SHA; si falla usar 6559.1, no avanzar. No auto-reintentos ni relajación de auth, firma, políticas, permisos, caducidad o single-use.

Diferenciar panel Faucet global y autoservicio Wallet owner; SCTEST1 ya está aprobado/publicado, no repetir transacción/registro. Una vez estable el GET owner, continuar creación/gestión de campaña en Wallet con autorización y fondos ERC20 separados. No crear campaña para diagnosticar el GET. Mantener hitos y porcentajes históricos 82/18 sin reponderar. PX1 legacy primera instalación no aplicable; PX5.4 segunda VPS Faucet requisito Mainnet, no bloqueo de Testnet.

Sin modificar TESTNET sin plan de rollback y respaldo. No incluir secretos, retos, firmas, URLs con query de proof ni SQLite en los ZIP. Auditoría append-only, manifiesto SHA, tres docs de continuidad, código y tests reales; suites generales/race diferidas por acuerdo. Próximo 6560 tras DEV 6559 o correcciones 6559.N.
