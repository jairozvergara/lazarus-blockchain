# LAZARUS Mainnet Validator Onboarding

Bienvenido a la red LAZARUS ($LAZARUSD). Esta guía detalla los pasos para unirte como validador externo a la mainnet `lazarus-mainnet-1`.

## Requisitos de Hardware (Mínimos)
- **CPU:** 4 Cores (Se recomienda soporte AVX-512 o ARM64 NEON).
- **RAM:** 8 GB DDR4.
- **Almacenamiento:** 100 GB NVMe SSD.
- **Red:** 1 Gbps, IP pública estática.

## Puertos Requeridos
Asegúrate de abrir los siguientes puertos en tu firewall:
- `26656` TCP: Comunicación P2P (Obligatorio).
- `26657` TCP: RPC Node (Opcional, si deseas proveer acceso RPC).
- `1317` TCP: API REST (Opcional).

## Script Automatizado
Para instalar dependencias, descargar el binario y conectar con el líder de la red (`2.29.220.165`), ejecuta:

```bash
curl -sL https://raw.githubusercontent.com/lazarus-project/lazarus/main/scripts/join-lazarus.sh | bash
```

## Configuración Manual
Si prefieres configurar manualmente:
1. `lazarusd init "TuNombre" --chain-id lazarus-mainnet-1`
2. Descarga el `genesis.json` del líder.
3. Configura `persistent_peers="<leader_id>@2.29.220.165:26656"` en `config.toml`.
4. Inicia el nodo y espera a que sincronice.

## Delegación de Tokens ($LAZARUSD)
Una vez tu nodo esté sincronizado con la red, debes crear el validador on-chain delegando tokens mínimos:

```bash
lazarusd tx staking create-validator \
  --amount=1000000ulaz \
  --pubkey=$(lazarusd tendermint show-validator) \
  --moniker="TuNombre" \
  --chain-id=lazarus-mainnet-1 \
  --commission-rate="0.10" \
  --commission-max-rate="0.20" \
  --commission-max-change-rate="0.01" \
  --min-self-delegation="1" \
  --from=tu_wallet \
  --fees=1500ulaz
```

## Reparto de Regalías (Marketplace)
Como validador, participarás automáticamente del reparto de regalías (15% por defecto, ajustable por gobernanza) por cada inferencia ZK-STARK procesada en la red LAZARUS.