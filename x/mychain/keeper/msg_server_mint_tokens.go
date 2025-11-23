package keeper

import (
	"context"

	"mychain/x/mychain/types"

	"cosmossdk.io/math"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) MintTokens(ctx context.Context, msg *types.MsgMintTokens) (*types.MsgMintTokensResponse, error) {
	_, err := k.addressCodec.StringToBytes(msg.Minter)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid minter address")
	}

	receiverAddr, err := k.addressCodec.StringToBytes(msg.Receiver)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid receiver address")
	}

	// Create coins to mint
	amount := math.NewIntFromUint64(msg.Amount)
	coins := sdk.NewCoins(sdk.NewCoin("token", amount))

	// Mint coins to the module account
	if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, coins); err != nil {
		return nil, errorsmod.Wrap(err, "failed to mint coins")
	}

	// Send minted coins to receiver
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, receiverAddr, coins); err != nil {
		return nil, errorsmod.Wrap(err, "failed to send coins to receiver")
	}

	return &types.MsgMintTokensResponse{}, nil
}
