# SCAVIUM Faucet Impl26 — PX5.1: tres roles en equipo — Corte 6528

## Estado y alcance (6 dic 2026)

- **Base actualmente aplicada**: DEV y TESTNET **6524**, confirmada por el operador. Migración Phase30 `20261206T192704Z` PASS, backup previo verificado, binario+JS SHA PASS, servicio PID 627389 en el registro proporcionado. No se ha interrogado de nuevo ese proceso.
- **Autenticación real 6524**: admin AUTHENTICATED, operator NOT_CONFIGURED, viewer NOT_CONFIGURED, observador 6520 `status=PARTIAL`. Dos HTTP 401 y un 200 en `/api/v1/admin/whoami`.
- **Política ya implementada en Go**: admin (supervisión y operaciones privilegiadas), operator (lecturas + POST `claim/{id}/retry` y `claim/{id}/cancel`), viewer (sólo lecturas permitidas). No ampliar la política por el hecho de crear nuevos tokens. Go `TestAdmin5418RouteRoleDenialMatrix` protege rutas registradas sin POST real.
- **Decisión de equipo**: habilitar operador y visor para separación de funciones; el administrador actual se mantiene reservado. En el futuro, tokens individuales/SSO/auditoría por persona serían otro hito, no requisito actual.

## Procedimiento supervisado, con dos fases y rollback

**No ejecutar estas acciones durante reclamos activos; coordinar ventana de mantenimiento con el equipo y preparar backup/recuperación del servicio.** El script 6525 no necesita cambios de código Go ni migraciones SQLite. No copiar los tokens a un chat, ticket, comandos de shell, captura, ZIP ni log.

1. Desde DEV copiar **solamente** `scripts/prepare-impl26-px51-team-roles-6525.py` al VPS, por ejemplo `scp scripts/prepare-impl26-px51-team-roles-6525.py usuario@faucet.testnet.scavium.network:/tmp/`. Antes de ejecutar, inspeccionar script local y confirmar privilegios root en el VPS.
2. En TESTNET, por `ssh -tt`, ejecutar `sudo python3 /tmp/prepare-impl26-px51-team-roles-6525.py --plan`. No modifica archivos. Exige env productivo root:root, 0600, no symlink. Debe mostrar admin configurado y dos roles opcionales ausentes.
3. Con ventana planificada, `sudo python3 /tmp/prepare-impl26-px51-team-roles-6525.py --prepare --confirm PREPARE_ROLES_6525`. **Sólo crea** un candidato y metadatos root-only en `/etc/scavium-faucet/`, **sin modificar env activo ni reiniciar**. Mantiene admin actual, genera secretos distintos y no los imprime. No repetir si ya existen los ficheros candidatos: revisar antes.
4. **Antes de activar**, el administrador responsable extrae únicamente los secretos de operador/visor del fichero candidato root-only y los distribuye por bóveda de secretos con acceso individual y canal autorizado. Evitar cualquier canal que escriba tokens en historial, stdout o registros. El script no realiza distribución automática ni imprime tokens. Restringir acceso y mantener política de rotación.
5. Confirmar que no existan reclamos activos y que se mantiene backup del release+SQLite de Phase30. Ejecutar durante ventana autorizada: `sudo python3 /tmp/prepare-impl26-px51-team-roles-6525.py --activate --confirm ACTIVATE_ROLES_6525`.
6. Esta activación compara huellas SHA256 del env original y candidato, conserva backup root-only, reemplaza **sólo** el env, reinicia `scavium-faucet.service` y usa **GET loopback** de `/api/v1/admin/whoami` para los tres roles. Ante fallo, intenta restaurar env anterior y reiniciar; revisar servicio aunque diga rollback. No se realizan mutaciones administrativas, pagos ni escrituras SQLite deliberadas.
7. Después, correr el verificador ya aplicado: `sudo python3 /tmp/accept-impl26-px51-roles-readonly-6520.py` (copiarlo antes si no está en `/tmp`). Objetivo `status=PASS`, tres `AUTHENTICATED`, `IDENTITY_VERIFIED_READ_ONLY`, `mutation_authorization=NOT_TESTED_LIVE`. Anotar `systemctl is-active scavium-faucet` y revisar salud/ready; si alguno falla, tratar como incidente y no declarar aceptado.
8. Confirmar almacenamiento seguro de credenciales y custodia del backup. Limpiar ficheros de staging ya obsoletos, **sólo tras** la aceptación y preservando el backup acordado. Para la retirada y rotación futura, coordinar procedimiento operativo separado.

### Límites de cierre de PX5.1

- PASS de `whoami` con tres credenciales demuestra **identidad y separación de tokens**, no autorización POST probada en vivo; la denegación de POST a roles inferiores se comprueba mediante router Go en memoria.
- HSTS, borde, XFF, firewall y aislamiento previos PASS según operador; no recontar como nuevos hallazgos.
- PX5.1 sólo puede declararse completo tras aceptación de identidad real + revisión de criterios de su matriz; crear un candidato local **no cierra** por sí solo el hito.
- El script requiere una variable ADMIN en `/etc/scavium-faucet/scavium-faucet.env` y que coincida con el entorno del proceso. Si hay `Environment=` overrides u otra gestión externa, detendrá activación; no forzar.
