# Impl26 iter955 - incremental acumulativo 946-955

Base completa de referencia: ZIP iter945. Este paquete acumula los cambios 946-955 y no requiere instalar incrementales intermedios.

## Ciclos internos verificables

- 953: inspección read-only rechaza claim vacío antes de acceso a RPC, además de configuración inválida, contexto nulo y cancelación. Cambio productivo mínimo en `sending_rpc_inspection_iter235.go` y nueva regresión.
- 954: transiciones sucesivas de head atrasado, finality insuficiente, bloque huérfano y receipt indisponible, con cierres físicos de SQLite y recuperación canónica posterior.
- 955: dos oleadas de seis conexiones independientes, primero con evidencia incierta y luego canónica, verificando confirmación durable única y cero rebroadcast.
- Verificador acumulativo de 944, 946-955: 5 repeticiones PASS local; nuevas pruebas con race: 2 repeticiones PASS local; go vet paquete SQLite: PASS local.

## Límites de aceptación

Las pruebas usan dobles RPC, no un nodo EVM vivo. No se ha ejecutado la suite completa `go test ./...` en este bloque. Las pruebas reales de EVM están diferidas por decisión del usuario hasta terminar las implementaciones. No se declara aceptación transversal X.1-X.7 ni finality garantizada frente a reorganizaciones profundas.

## Pendientes

1. Completar auditoría y criterios trazables de X.1-X.7, autorización on-chain X.7 y comportamiento de worker frente a reorg/finality.
2. Revisar rutas productivas adicionales, almacenamiento y estados de recuperación bajo fallos y procesos competidores.
3. Ejecutar suite completa, race global y aceptación EVM real cuando corresponda.

Estimaciones históricas sin recalcular: journal 97%, concurrencia 96%, reorg/finality 95%, X.5 97%, PhaseX 82% (18% restante). No son métricas objetivas.

**Recomendación:** conservar como acumulativo de trabajo y esperar antes de aplicarlo, salvo que se quiera validar anticipadamente la corrección puntual de frontera de entrada.
