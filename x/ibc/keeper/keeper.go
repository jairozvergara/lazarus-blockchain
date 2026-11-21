package keeper

type Keeper struct {
	storeKey string
}

func NewKeeper(storeKey string) *Keeper {
	return &Keeper{storeKey: storeKey}
}

func (k Keeper) VerifyZkProof(proof string) bool {
	return len(proof) > 0
}
