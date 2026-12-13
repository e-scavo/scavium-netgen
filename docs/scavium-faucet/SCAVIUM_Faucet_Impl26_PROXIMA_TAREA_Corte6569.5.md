# SCAVIUM Faucet — Implementación 26 — Próxima tarea desde 6569.5

## Acción inmediata

Aplicar **una sola vez** el incremental 6569.5 sobre el ZIP 6569.4 implementado que el usuario adjuntó. No aplicar el paquete documental de continuidad como requisito previo. Seguir las instrucciones de ENTREGA 6569.5 y conservar la base completa como respaldo.

Ejecutar en DEV:

```bash
GO_BUILD_TIMEOUT=600s GO_TEST_TIMEOUT=600s \
  bash scripts/check-impl26-functional-6569.5.sh
```

Esperado: dos pasadas 95/50, verificador y cadena histórica PASS, guard canónico sin violaciones, vet/builds y pruebas Python aprobados. Usar Go 1.24.13 del operador; la suite integral sigue diferida.

## Medición externa

Regenerar los informes habituales con Staticcheck 2025.1.1/0.6.1 y gopls v0.19.0. Conservar su salida y exit code reales. Después:

```bash
python3 scripts/impl26/verify_warnings_6569_5.py \
  --staticcheck-report logs/staticcheck-report.txt \
  --gopls-report logs/gopls-report.txt
```

Previsión: 108 SA1012 revisados en Staticcheck;108 únicos gopls,216 líneas si repite plataformas. Gofmt sin pendientes. Cualquier otro hallazgo o posición diferente provoca fallo y revisión; no se amplía automáticamente el inventario permitido. El modo sin reportes solo valida fuentes y lo declara explícitamente.

La permanencia de los 108 avisos deliberados no significa que queden 108 defectos sin implementar. Su clasificación ya está completa, sus casos negativos se conservan y ninguna regla se deshabilitó. No intentar eliminarlos sustituyendo nil por un contexto válido.

## Estado que se conserva mientras se acepta el paquete

- TESTNET 6569.2 es la última versión confirmada; este corte no incluye despliegue.
- APPLY contable, replay y POST-APPLY ya PASS. No repetirlos.
- Piloto SCTEST1: 2 acreditados/1 distribuido/1 disponible; conservar journals y saldo.
- X.5 global histórico 82%/18%, sin nueva medición ponderada.

Después de aceptar esta limpieza, retomar el hito funcional pendiente según la siguiente instrucción del usuario: nuevo registro/publicación provisional por owner y aceptaciones de invitaciones/allowlists/recuperación de mutaciones. El registro debe tener curation_status=provisional, published=true y distribution_enabled=false. El token legacy existente no reemplaza esa evidencia.
