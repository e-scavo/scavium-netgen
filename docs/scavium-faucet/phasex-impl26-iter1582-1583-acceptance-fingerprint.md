# Impl26 — iteraciones 1582–1583

Base: acumulativo 1581, diferencial acumulado desde repositorio 1471.

## 1582: entorno Go

Las huellas del verificador por paquetes y de la aceptación integral ahora consideran GOWORK, GOENV, GODEBUG y opciones CGO_CFLAGS, CGO_CPPFLAGS, CGO_CXXFLAGS, CGO_LDFLAGS además de la configuración existente. Regresión adversarial verifica que cambiar GODEBUG y CGO_CFLAGS altera la huella integral. PASS.

## 1583: fuentes auxiliares

Las huellas incorporan archivos JavaScript, TypeScript, CSS, templates, binarios de fixtures y Makefile, antes omitidos. Regresión adversarial verifica alteraciones de JavaScript y Makefile. PASS.

## Verificaciones reales

PASS: verify-impl26-iter1582-go-env-fingerprint-test.py, verify-impl26-iter1580-acceptance-snapshot-test.py, verify-impl26-iter1581-full-acceptance-gate-test.py, go test worker y faucet. La prueba prolongada verify-impl26-iter1570-resumable-test.py no finalizó dentro del timeout de esta pasada: no certificada. Aceptación integral 1396 y race general: pendientes.

No modificar go.mod/go.sum ni el contrato de persistencia. Go 1.23.2 con GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local. Estimación global histórica 82% / 18%, sin recertificación funcional. No aplicar el acumulativo todavía.
