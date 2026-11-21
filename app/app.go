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

	// Fase 3 & 4: MsgServers y Router de Transacciones ABCI
	TokenMsgServer       tokenkeeper.MsgServer
	ComputationMsgServer computationkeeper.MsgServer
	MarketplaceMsgServer marketplacekeeper.MsgServer
	SlashingMsgServer    slashingkeeper.MsgServer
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

	// 2. Instanciamos los guardianes de base de datos pasándoles sus llaves asignadas
	tokenKeeper := tokenkeeper.NewKeeper(nil, tokenKey)
	computationKeeper := computationkeeper.NewKeeper(nil, computationKey)
	marketplaceKeeper := marketplacekeeper.NewKeeper(nil, marketplaceKey, tokenKeeper)
	mathBridge := computationkeeper.NewMathBridge()
	slashingKeeper := slashingkeeper.NewKeeper(nil, slashingKey, tokenKeeper, mathBridge)

	// 3. Instanciamos los MsgServers para enrutamiento ABCI
	tokenMsgServer := tokenkeeper.NewMsgServerImpl(tokenKeeper)
	computationMsgServer := computationkeeper.NewMsgServerImpl(computationKeeper)
	marketplaceMsgServer := marketplacekeeper.NewMsgServerImpl(marketplaceKeeper)
	slashingMsgServer := slashingkeeper.NewMsgServerImpl(slashingKeeper)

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
		TokenMsgServer:       tokenMsgServer,
		ComputationMsgServer: computationMsgServer,
		MarketplaceMsgServer: marketplaceMsgServer,
		SlashingMsgServer:    slashingMsgServer,
	}

	lazarusApp.TxHandler = NewTxHandler(lazarusApp)
	return lazarusApp
}
