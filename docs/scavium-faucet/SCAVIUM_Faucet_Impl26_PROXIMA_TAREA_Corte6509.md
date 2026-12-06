# PROXIMA TAREA - Impl26 despues de 6509

1. Partir del corte 6509 acumulado, manteniendo **6500 como ultima base aplicada confirmada**. Siguiente numeracion principal **6510**; entregar siempre ZIP acumulativo desde 6500 hasta nueva confirmacion del operador.
2. Priorizar cierre general PX5.2 con QA de navegador real y aceptacion externa, despues de aplicar/compilar en DEV y preparar Phase30 (backup automatico, rollback, pruebas read-only del pago ya confirmado). No crear claim ni pago adicional para aceptacion.
3. Continuar implementando pendientes funcionales independientes de PX1, PX5.1, PX5.3, PX5.4 y PX6.1 aunque haya infraestructura bloqueada. No acumular endurecimientos marginales por encima del cierre. Externalizar evidencia de finales de hito sin declararlos PASS por simulaciones.
4. QA focal, go build y go vet segun partes modificadas. Suites integrales/race diferidas; operador las ejecutara en su entorno. No modificar datos productivos ni servicio systemd desde el chat.
5. Mantener auditoria append-only, matriz, progreso historico **82%/18%** sin porcentaje X.5 infundado, tres documentos de continuidad, manifiesto SHA256 e integridad verificable.

**Recomendacion actual:** continuar acumulando; aplicacion DEV del paquete 6501-6509 opcional por ahora, obligatoria antes del despliegue y aceptacion real del bloque.
