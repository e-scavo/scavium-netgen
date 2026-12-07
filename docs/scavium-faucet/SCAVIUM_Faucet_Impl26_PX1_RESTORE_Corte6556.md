# SCAVIUM Faucet — PX1: ensayo de restauración aislada primera instalación (6556)

**Objeto real:** recuperar temporalmente una copia SQLite offline ya existente, para comprobar que abre con SQLite normal en un directorio diferente, conserva integridad, relaciones y marcadores de esquema, y admite una escritura dentro de una transacción que se revierte. **No** migra bases legacy inexistentes. **No** copia el fichero productivo vivo, no restaura el servicio ni prueba recuperación de un nodo ante desastre.

La primera instalación Testnet de Faucet fue evolucionando con migraciones propias. La aceptación de migrar una instalación anterior se clasifica como **NO APLICABLE CONDICIONALMENTE**, no como pendiente bloqueante si no existe esa fuente. El ensayo 6556 ayuda al respaldo actual, pero **solo un resultado con un snapshot auténtico y procedencia confirmada por el operador** puede convertirse en evidencia de aceptación operativa de la copia. La política Mainnet sigue requiriendo ensayo real de recuperación adecuado.

### Preparar en DEV sin acceder al servicio activo

```bash
cd ~/scavium/scavium-netgen
python3 scripts/impl26/rehearse_px1_first_install_restore_6556.py --plan
```

La ejecución requiere una SQLite **ya aislada y consistente** (por ejemplo un respaldo SQLite realizado previamente mediante API de backup transaccional), con permisos `0600`, sin symlinks, sin hardlinks ni archivos `-wal/-shm/-journal`, y ubicada **fuera** de `/var/lib/scavium-faucet`. Nunca se debe proporcionar la base viva como argumento. No proporcionar copias, claves, rutas privadas ni registros individuales en el chat.

Tras autorización, solo sobre una copia real *ya existente* y con inventario de migraciones del repo accesible localmente:

```bash
python3 scripts/impl26/rehearse_px1_first_install_restore_6556.py \
  --execute \
  --confirm REHEARSE_OFFLINE_PX1_RESTORE_6556 \
  --offline-snapshot '/RUTA/PRIVADA/DE/UN/BACKUP-CONSISTENTE.db' \
  --migration-dir cmd/scavium-faucet/migrations
```

El programa ejecuta primero el verificador offline 6554, abre el origen exclusivamente para lectura segura, lo copia a una carpeta temporal privada en `/tmp`, abre **solo la copia recuperada** `mode=rw`, comprueba integridad y FK, ejecuta `BEGIN IMMEDIATE / CREATE TABLE / INSERT / ROLLBACK`, verifica que los datos y migraciones coinciden y elimina el clon. Confirma hash estable del origen antes y después. Por seguridad, rechaza entradas mayores de 2 GiB para esta herramienta puntual; no modificar el límite sin evaluación. Si falla, **no** extraer la SQLite al chat ni ejecutar migraciones/correcciones sobre producción. La salida contiene resultados agregados, sin rutas ni datos.

**Límite:** `PASS` sintético en DEV demuestra el ensayo de la herramienta, no la recuperación de una copia real; `PASS` sobre copia real acredita únicamente una **restauración aislada funcional**, NO la restauración de servicio ni cumplimiento Mainnet. La base actual puede tener WAL en vivo; jamás usar `immutable=1` sobre esa base activa.
