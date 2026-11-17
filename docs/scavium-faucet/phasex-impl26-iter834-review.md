# Iter834 - revisión de contrato de observaciones

Base: ZIP completo 827 + acumulativo 833. Implementación 26 sin renumerar.

## Defecto detectado y corregido

El test 832 asumía erróneamente que reintentos con ambigüedad debían conservar exactamente una observación. El código productivo `inspectAndRecordSendingObservationWithID` registra una nueva observación diagnóstica por cada inspección completa, antes de la segunda lectura canónica. El mock 832, además, activaba el fallo desde la primera lectura de los reintentos porque observaba cualquier registro previo. Esto invalidaba la intención de probar la segunda lectura en cada intento.

Se corrigió el mock para activar cada fallo solamente después de la nueva observación del intento correspondiente. Se exige exactamente una observación adicional por intento fallido, cero pruebas de confirmación, estado pendiente y cero broadcasts. Una lectura estable posterior puede confirmar una única vez.

## Límites

Revisión estática y gofmt solamente; sin compilación ni ejecución Go 1.24 en este entorno. La aceptación operativa permanece diferida. Los porcentajes históricos PhaseX 82% y X.5 97% no cambian. Este acumulativo no está certificado para aplicación.
