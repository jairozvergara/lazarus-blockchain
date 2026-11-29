package main

import (
	"encoding/hex"
	"fmt"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/multisig"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func main() {
	config := sdk.GetConfig()
	config.SetBech32PrefixForAccount("lazarus", "lazaruspub")

	pub1Bytes, _ := hex.DecodeString("443653cafd61f855f229dc0fd94d98262046d77e7c7d294ee50c6be7701a91b5")
	pub2Bytes, _ := hex.DecodeString("bfafef2a34fc21a97d362e46b3f27d622b03aeaa6164e4651989390db04e3892")
	pub3Bytes, _ := hex.DecodeString("58ebd8130505ca36ef45deb3bd52e97b3ef0ab17dba15d832447a42b0186f4f1")

	pub1 := &ed25519.PubKey{Key: pub1Bytes}
	pub2 := &ed25519.PubKey{Key: pub2Bytes}
	pub3 := &ed25519.PubKey{Key: pub3Bytes}

	pk := multisig.NewLegacyAminoPubKey(2, []cryptotypes.PubKey{pub1, pub2, pub3})
	addr := sdk.AccAddress(pk.Address())
	fmt.Println(addr.String())
}
