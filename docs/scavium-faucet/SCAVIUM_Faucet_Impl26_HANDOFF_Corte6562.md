# SCAVIUM Faucet — Impl26 PhaseX / Corte DEV 6562 — HANDOFF

## Fuente de verdad

- Base operador: ZIP completo DEV **6561.1** (`scavium-netgen-phaseX.impl26.iter6561.1.implementado(1).zip`). Solo aplicar ZIP diferencial **6562** sobre esa base o una copia verificablemente idéntica. No aplicar el ZIP de dependencias como código.
- TESTNET permanece con binario **6561**, PID histórico 694053, SHA256 `39dfb05426f13220ebf7fac1ad94261c0046e10389044cdc6bfa1b18dc572547` de su despliegue. La entrega DEV 6562 **no está desplegada ni autorizada** en servidor.
- Campaña real **`sctest1-pilot-1`** existe; NO crear duplicados. Owner `0x22d35d752a4204cc58e3fa93e944a8cced35c310`; SCTEST1 ERC20 `0xE8169c2f1285302629a0a99cB852a9f9829047E9`; budget 2e18; `enabled=false`. Distribuidor público TESTNET anterior `0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4`; 9-dic 2026 inspector: SCV nativo 9994666876889494944000000 wei, SCTEST1=0. Saldos **históricos**, revalidar antes de cualquier intervención.
- Mantener backend Faucet y Wallet Flutter como repositorios independientes. Wallet Phase10 impl16.3 conoce campaña, no incorpora todavía este panel. Contrato técnico de UI en `SCAVIUM_Faucet_Impl26_FUNDING_WALLET_API_Corte6562.md`.

## Qué hace 6562

1. Migraciones 112/113 crean ledger de depósitos confirmados SCTEST1 y SCV por campaña, reservas de reclamos y trigger de campaña obligatoria para tokens `wallet_registration` ERC20.
2. Verificador RPC solo lectura: chain ID, transacción EIP-155 desde propietario, transfer directo y evento ERC20 exacto, recibo canónico, altura suficiente y comprobación repetida. Sin claves ni envíos.
3. API firmada owner `GET /api/v1/wallet/campaigns/{id}/funding` y `POST /api/v1/wallet/campaigns/{id}/funding/deposits`, con alias `/api/v1/faucet/...`. Créditos y consumo de challenge dentro de la misma transacción; tx hash único mundial; HTTP 201/409/401/404/422/503 según caso.
4. Snapshot de presupuesto, aportes, uso confirmado, pending, disponibles, liquidez onchain global y SCV previsto; todos enteros exactos como strings; acceso solo propietario.
5. Admisión de reclamos: `token_id` ERC20 propietario requiere `campaign_id` o invitación válida, se comprueba campaña habilitada y presupuesto/token/gas disponibles bajo escritor SQLite. Sender verifica saldo de token y reserva SCV antes de firma/nonce, preserva fondos de otras campañas y nativos. Watcher ata consumo de gas real al recibo terminal y exige evento ERC20 exacto del emisor para claims financiados.
6. Preflight de PUT firmado de owner exige cobertura completa de presupuesto actual y gas estimado antes de activar. Persistencia y guard del sender siguen aplicando si un administrador manipula directamente el estado: no hay acceso libre a reservas por vía alternativa.

## Pruebas y estado

- Runner `scripts/check-impl26-functional-6562.sh`: 2 pasadas por defecto; Go focal, regresiones previas, Python negativos, verificador SHA256 y cadena histórica; sin global/race.
- Verificador `python3 scripts/impl26/verify_impl26_delivery_6562.py --check-cut-6562` valida contenido exacto, manifiesto, fuentes anteriores archivadas y prefijo histórico de auditoría. No utiliza enlaces duros cruzando sistemas de archivos.
- El corte es **implementación DEV**, no aceptación operativa en TESTNET ni confirmación de distribución; se requieren aplicación operador DEV, plan/backup/rollback y autorización separada para desplegar.
- Sin token, gas, campañas, registros, fondos ni claims creados o modificados en redes remotas durante este trabajo.

## Riesgos y límites explícitos

- Dinero real no se mueve por el endpoint de depósitos: se registra un tx ya confirmado. Aportes solo desde el owner; no sponsor, multisender, `transferFrom`, retiro, reembolso ni escrow contractual. Los saldos físicos son compartidos. Una operación externa con la clave distribuidora por fuera del sender no puede ser detenida por SQLite; la detección de insolvencia falla cerrado.
- El precio de gas es dinámico. Reserva 3×100000×precio sugerido por claim, pero puede quedar insuficiente si luego sube el precio; no reintenta automáticamente ni relaja fondos. La conciliación usa gas efectivo del recibo; cualquier excedente requiere revisión.
- Confirmaciones canónicas se validan en acreditación; no existe todavía un monitor continuo de reorg de depósitos antiguos. El cierre completo económico para MAINNET exige aceptación adversarial adicional y modelo de custodia/gobernanza.
- El panel Wallet debe mostrar `token_available_wei`/`gas_available_wei` **atribuidos**; nunca etiquetar `distributor_*` como fondos de owner.
- Dos RPC ya operan; segunda VPS Faucet para failover distribuido sigue pendiente. PX1 legacy genuine N/A first install. Cierre global histórico **82% / 18%**, X.5 no recalculado.
