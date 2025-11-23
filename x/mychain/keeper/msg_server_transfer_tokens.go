package keeper

import (
	"context"

	"mychain/x/mychain/types"

	"cosmossdk.io/math"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) TransferTokens(ctx context.Context, msg *types.MsgTransferTokens) (*types.MsgTransferTokensResponse, error) {
	senderAddr, err := k.addressCodec.StringToBytes(msg.Sender)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid sender address")
	}

	recipientAddr, err := k.addressCodec.StringToBytes(msg.Recipient)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid recipient address")
	}

	// Create coins to transfer
	amount := math.NewIntFromUint64(msg.Amount)
	coins := sdk.NewCoins(sdk.NewCoin("token", amount))

	// Transfer coins from sender to recipient
	if err := k.bankKeeper.SendCoinsFromAccountToAccount(ctx, senderAddr, recipientAddr, coins); err != nil {
		return nil, errorsmod.Wrap(err, "failed to transfer coins")
	}

	return &types.MsgTransferTokensResponse{}, nil
}
