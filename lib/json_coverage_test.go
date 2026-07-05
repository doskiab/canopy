package lib

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDoubleSignerMarshalJSON(t *testing.T) {
	ds := &DoubleSigner{Id: []byte("signer1"), Heights: []uint64{10, 20, 30}}

	jsonBytes, err := json.Marshal(ds)
	require.NoError(t, err)
	require.NotEmpty(t, jsonBytes)

	var got DoubleSigner
	require.NoError(t, json.Unmarshal(jsonBytes, &got))
	require.Equal(t, ds.Heights, got.Heights)
	require.Equal(t, ds.Id, got.Id)
}

func TestSlashRecipientsMarshalJSON(t *testing.T) {
	sr := &SlashRecipients{
		DoubleSigners: []*DoubleSigner{
			{Id: []byte("signer1"), Heights: []uint64{1, 2}},
		},
	}

	jsonBytes, err := json.Marshal(sr)
	require.NoError(t, err)
	require.NotEmpty(t, jsonBytes)

	var got SlashRecipients
	require.NoError(t, json.Unmarshal(jsonBytes, &got))
	require.Len(t, got.DoubleSigners, 1)
	require.Equal(t, sr.DoubleSigners[0].Heights, got.DoubleSigners[0].Heights)
}

func TestLockOrderMarshalJSON(t *testing.T) {
	addr := newTestAddressBytes(t)
	lo := &LockOrder{
		OrderId:             []byte("order1"),
		ChainId:             5,
		BuyerReceiveAddress: addr,
		BuyerSendAddress:    addr,
		BuyerChainDeadline:  100,
	}

	jsonBytes, err := json.Marshal(lo)
	require.NoError(t, err)
	require.NotEmpty(t, jsonBytes)

	var got LockOrder
	require.NoError(t, json.Unmarshal(jsonBytes, &got))
	require.Equal(t, lo.OrderId, got.OrderId)
	require.Equal(t, lo.ChainId, got.ChainId)
	require.Equal(t, lo.BuyerReceiveAddress, got.BuyerReceiveAddress)
	require.Equal(t, lo.BuyerSendAddress, got.BuyerSendAddress)
	require.Equal(t, lo.BuyerChainDeadline, got.BuyerChainDeadline)
}

func TestCloseOrderMarshalJSON(t *testing.T) {
	co := &CloseOrder{
		OrderId:    []byte("order1"),
		ChainId:    3,
		CloseOrder: true,
	}

	jsonBytes, err := json.Marshal(co)
	require.NoError(t, err)
	require.NotEmpty(t, jsonBytes)

	var got CloseOrder
	require.NoError(t, json.Unmarshal(jsonBytes, &got))
	require.Equal(t, co.OrderId, got.OrderId)
	require.Equal(t, co.ChainId, got.ChainId)
	require.Equal(t, co.CloseOrder, got.CloseOrder)
}

func TestCheckpointMarshalJSON(t *testing.T) {
	cp := &Checkpoint{
		Height:    100,
		BlockHash: []byte("hashvalue"),
	}

	jsonBytes, err := json.Marshal(cp)
	require.NoError(t, err)
	require.NotEmpty(t, jsonBytes)

	var got Checkpoint
	require.NoError(t, json.Unmarshal(jsonBytes, &got))
	require.Equal(t, cp.Height, got.Height)
	require.Equal(t, cp.BlockHash, got.BlockHash)
}

func TestBlockResultToBlock(t *testing.T) {
	t.Run("empty transactions", func(t *testing.T) {
		br := &BlockResult{
			BlockHeader: &BlockHeader{Height: 1, NetworkId: 1},
		}
		block, err := br.ToBlock()
		require.NoError(t, err)
		require.NotNil(t, block)
		require.Equal(t, br.BlockHeader, block.BlockHeader)
		require.Empty(t, block.Transactions)
	})

	t.Run("with transactions", func(t *testing.T) {
		tx := &Transaction{
			MessageType:   "test",
			Time:          1,
			CreatedHeight: 1,
			NetworkId:     1,
			ChainId:       1,
		}
		txBytes, err := Marshal(tx)
		require.NoError(t, err)

		br := &BlockResult{
			BlockHeader: &BlockHeader{Height: 1, NetworkId: 1},
			Transactions: []*TxResult{
				{Transaction: tx},
			},
		}
		block, err := br.ToBlock()
		require.NoError(t, err)
		require.NotNil(t, block)
		require.Len(t, block.Transactions, 1)
		require.Equal(t, txBytes, block.Transactions[0])
	})
}

func TestBlockResultsNew(t *testing.T) {
	br := &BlockResults{}
	got := br.New()
	require.NotNil(t, got)
	_, ok := got.(*BlockResults)
	require.True(t, ok)
}
