package app

import (
	"io"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/x/auth"
	"github.com/cosmos/cosmos-sdk/x/bank"
	"github.com/cosmos/cosmos-sdk/x/staking"
	"github.com/cometbft/cometbft/libs/log"
	dbm "github.com/cometbft/cometbft-db"
	
	// Importación modular de almacenamiento v0.50
	storetypes "cosmossdk.io/store/types"

	tokenkeeper "lazarus/x/token/keeper"
	computationkeeper "lazarus/x/computation/keeper"
	marketplacekeeper "lazarus/x/marketplace/keeper"
	slashingkeeper "lazarus/x/slashing/keeper"
	oraclekeeper "lazarus/x/oracle/keeper"
	govkeeper "lazarus/x/gov/keeper"
	wasmkeeper "lazarus/x/wasm/keeper"
	ibckeeper "lazarus/x/ibc/keeper"
)

// Name define el identificador único del motor del framework
const Name = "lazarus"

// LazarusApp estructura los administradores de estado y módulos nativos
type LazarusApp struct {
	BasicManager *module.BasicManager
	Codec        codec.Codec
	
	// Fase 4: Módulo Económico
	TokenKeeper  tokenkeeper.Keeper
	TokenKey     *storetypes.KVStoreKey

	// Fase 5: Módulo de IA y Cómputo Heterogéneo
	ComputationKeeper computationkeeper.Keeper
	ComputationKey    *storetypes.KVStoreKey

	// Fase 2 (Marketplace): Módulo de Modelos Encriptados PHE
	MarketplaceKeeper marketplacekeeper.Keeper
	MarketplaceKey    *storetypes.KVStoreKey

	// Fase 4: Módulo de Arbitraje de Fraude y Slashing
	SlashingKeeper slashingkeeper.Keeper
	SlashingKey    *storetypes.KVStoreKey

	// Fase 8: Módulo de Oráculos de Datos Deterministas para IA
	OracleKeeper oraclekeeper.Keeper
	OracleKey    *storetypes.KVStoreKey

	// Fase 14: Gobernanza y Canary Upgrades
	GovKeeper *govkeeper.Keeper

	// Fase 12: CosmWasm e IBC
	WasmKeeper *wasmkeeper.Keeper
	IbcKeeper  *ibckeeper.Keeper

	// MsgServers y Router de Transacciones ABCI
	TokenMsgServer       tokenkeeper.MsgServer
	ComputationMsgServer computationkeeper.MsgServer
	MarketplaceMsgServer marketplacekeeper.MsgServer
	SlashingMsgServer    slashingkeeper.MsgServer
	OracleMsgServer      oraclekeeper.MsgServer
	WasmMsgServer        wasmkeeper.MsgServer
	IbcMsgServer         ibckeeper.MsgServer
	GovMsgServer         govkeeper.MsgServer
	TxHandler            *TxHandler
}

// NewLazarusApp constructor de inicialización de la instancia del nodo
func NewLazarusApp(
	logger log.Logger,
	db dbm.DB,
	traceStore io.Writer,
	loadLatest bool,
	appOpts map[string]interface{},
) *LazarusApp {
	
	// Inicialización del gestor con los componentes mínimos del Cosmos SDK
	basicManager := module.NewBasicManager(
		auth.AppModuleBasic{},
		bank.AppModuleBasic{},
		staking.AppModuleBasic{},
	)

	// 1. Instanciamos las llaves de almacenamiento persistente
	tokenKey := storetypes.NewKVStoreKey("token")
	computationKey := storetypes.NewKVStoreKey("computation")
	marketplaceKey := storetypes.NewKVStoreKey("marketplace")
	slashingKey := storetypes.NewKVStoreKey("slashing")
	oracleKey := storetypes.NewKVStoreKey("oracle")

	// 2. Instanciamos los guardianes de base de datos pasándoles sus llaves asignadas
	tokenKeeper := tokenkeeper.NewKeeper(nil, tokenKey)
	computationKeeper := computationkeeper.NewKeeper(nil, computationKey)
	marketplaceKeeper := marketplacekeeper.NewKeeper(nil, marketplaceKey, tokenKeeper)
	mathBridge := computationkeeper.NewMathBridge()
	slashingKeeper := slashingkeeper.NewKeeper(nil, slashingKey, tokenKeeper, mathBridge)
	oracleKeeper := oraclekeeper.NewKeeper(nil, oracleKey)
	govKeeper := govkeeper.NewKeeper("gov", marketplaceKeeper, oracleKeeper)
	wasmKeeper := wasmkeeper.NewKeeper()
	ibcKeeper := ibckeeper.NewKeeper("ibc", tokenKeeper)

	// 3. Instanciamos los MsgServers para enrutamiento ABCI
	tokenMsgServer := tokenkeeper.NewMsgServerImpl(tokenKeeper)
	computationMsgServer := computationkeeper.NewMsgServerImpl(computationKeeper)
	marketplaceMsgServer := marketplacekeeper.NewMsgServerImpl(marketplaceKeeper)
	slashingMsgServer := slashingkeeper.NewMsgServerImpl(slashingKeeper)
	oracleMsgServer := oraclekeeper.NewMsgServerImpl(oracleKeeper)
	wasmMsgServer := wasmkeeper.NewMsgServerImpl(wasmKeeper)
	ibcMsgServer := ibckeeper.NewMsgServerImpl(ibcKeeper)
	govMsgServer := govkeeper.NewMsgServer(govKeeper)

	lazarusApp := &LazarusApp{
		BasicManager:         &basicManager,
		TokenKeeper:          tokenKeeper,
		TokenKey:             tokenKey,
		ComputationKeeper:    computationKeeper,
		ComputationKey:       computationKey,
		MarketplaceKeeper:    marketplaceKeeper,
		MarketplaceKey:       marketplaceKey,
		SlashingKeeper:       slashingKeeper,
		SlashingKey:          slashingKey,
		OracleKeeper:         oracleKeeper,
		OracleKey:            oracleKey,
		GovKeeper:            govKeeper,
		WasmKeeper:           wasmKeeper,
		IbcKeeper:            ibcKeeper,
		TokenMsgServer:       tokenMsgServer,
		ComputationMsgServer: computationMsgServer,
		MarketplaceMsgServer: marketplaceMsgServer,
		SlashingMsgServer:    slashingMsgServer,
		OracleMsgServer:      oracleMsgServer,
		WasmMsgServer:        wasmMsgServer,
		IbcMsgServer:         ibcMsgServer,
		GovMsgServer:         govMsgServer,
	}

	lazarusApp.TxHandler = NewTxHandler(lazarusApp)
	return lazarusApp
}
