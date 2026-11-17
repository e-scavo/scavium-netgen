# Implementacion 26 - iteracion 877 (acumulativa sobre 864)

Se extiende la validacion de identidad canonica del journal firmado (875-876) a las rutas de lectura. `ListUnresolvedSignedAttempts` rechaza IDs con espacios iniciales/finales antes de entregar evidencia al reconciliador. `SignedTransactionAttempt` rechaza consultas con identificadores no canonicos. Regresion: `TestSignedRead877RejectsNonCanonicalHistoricalClaim`.

Este corte no autoriza rebroadcast ni certifica recuperacion EVM E2E. Se preserva el requisito de aplicar un unico ZIP acumulativo sobre la base completa 864. Las suites Go y race requieren ejecucion con Go >=1.24 en el entorno de aceptacion.
