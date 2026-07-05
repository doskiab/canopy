package lib

import (
	"testing"

	"github.com/canopy-network/canopy/lib/crypto"
	"github.com/stretchr/testify/require"
)

func TestCertificateResultEquals(t *testing.T) {
	addr := newTestAddressBytes(t)

	base := func() *CertificateResult {
		return &CertificateResult{
			RewardRecipients: &RewardRecipients{
				PaymentPercents: []*PaymentPercents{
					{Address: addr, Percent: 100, ChainId: 1},
				},
			},
			SlashRecipients: &SlashRecipients{},
			Retired:         false,
		}
	}

	t.Run("equal results", func(t *testing.T) {
		a, b := base(), base()
		require.True(t, a.Equals(b))
	})

	t.Run("nil x", func(t *testing.T) {
		var a *CertificateResult
		require.False(t, a.Equals(base()))
	})

	t.Run("nil y", func(t *testing.T) {
		require.False(t, base().Equals(nil))
	})

	t.Run("different retired", func(t *testing.T) {
		a, b := base(), base()
		b.Retired = true
		require.False(t, a.Equals(b))
	})

	t.Run("different reward recipients", func(t *testing.T) {
		a, b := base(), base()
		b.RewardRecipients.PaymentPercents[0].Percent = 50
		require.False(t, a.Equals(b))
	})
}

func TestRewardRecipientsEquals(t *testing.T) {
	addr := newTestAddressBytes(t)

	mk := func() *RewardRecipients {
		return &RewardRecipients{
			PaymentPercents: []*PaymentPercents{
				{Address: addr, Percent: 100, ChainId: 1},
			},
			NumberOfSamples: 5,
		}
	}

	t.Run("both nil", func(t *testing.T) {
		var a, b *RewardRecipients
		require.True(t, a.Equals(b))
	})

	t.Run("one nil", func(t *testing.T) {
		require.False(t, mk().Equals(nil))
		var a *RewardRecipients
		require.False(t, a.Equals(mk()))
	})

	t.Run("equal", func(t *testing.T) {
		require.True(t, mk().Equals(mk()))
	})

	t.Run("different length", func(t *testing.T) {
		a := mk()
		b := mk()
		b.PaymentPercents = append(b.PaymentPercents, &PaymentPercents{Address: addr, Percent: 10, ChainId: 2})
		require.False(t, a.Equals(b))
	})

	t.Run("different chain id", func(t *testing.T) {
		a, b := mk(), mk()
		b.PaymentPercents[0].ChainId = 99
		require.False(t, a.Equals(b))
	})

	t.Run("different address", func(t *testing.T) {
		a, b := mk(), mk()
		b.PaymentPercents[0].Address = newTestAddressBytes(t, 1)
		require.False(t, a.Equals(b))
	})

	t.Run("different percent", func(t *testing.T) {
		a, b := mk(), mk()
		b.PaymentPercents[0].Percent = 50
		require.False(t, a.Equals(b))
	})

	t.Run("different number of samples", func(t *testing.T) {
		a, b := mk(), mk()
		b.NumberOfSamples = 10
		require.False(t, a.Equals(b))
	})
}

func TestSlashRecipientsEquals(t *testing.T) {
	mk := func() *SlashRecipients {
		return &SlashRecipients{
			DoubleSigners: []*DoubleSigner{
				{Id: []byte("signer1"), Heights: []uint64{1, 2, 3}},
			},
		}
	}

	t.Run("both nil", func(t *testing.T) {
		var a, b *SlashRecipients
		require.True(t, a.Equals(b))
	})

	t.Run("one nil", func(t *testing.T) {
		require.False(t, mk().Equals(nil))
	})

	t.Run("equal", func(t *testing.T) {
		require.True(t, mk().Equals(mk()))
	})

	t.Run("different count", func(t *testing.T) {
		a, b := mk(), mk()
		b.DoubleSigners = append(b.DoubleSigners, &DoubleSigner{Id: []byte("signer2"), Heights: []uint64{4}})
		require.False(t, a.Equals(b))
	})

	t.Run("different id", func(t *testing.T) {
		a, b := mk(), mk()
		b.DoubleSigners[0].Id = []byte("different")
		require.False(t, a.Equals(b))
	})

	t.Run("different heights", func(t *testing.T) {
		a, b := mk(), mk()
		b.DoubleSigners[0].Heights = []uint64{9, 8, 7}
		require.False(t, a.Equals(b))
	})
}

func TestCheckpointEquals(t *testing.T) {
	mk := func() *Checkpoint {
		return &Checkpoint{Height: 100, BlockHash: []byte("hash123")}
	}

	t.Run("both nil", func(t *testing.T) {
		var a, b *Checkpoint
		require.True(t, a.Equals(b))
	})

	t.Run("one nil", func(t *testing.T) {
		require.False(t, mk().Equals(nil))
		var a *Checkpoint
		require.False(t, a.Equals(mk()))
	})

	t.Run("equal", func(t *testing.T) {
		require.True(t, mk().Equals(mk()))
	})

	t.Run("different hash", func(t *testing.T) {
		a, b := mk(), mk()
		b.BlockHash = []byte("other")
		require.False(t, a.Equals(b))
	})

	t.Run("different height", func(t *testing.T) {
		a, b := mk(), mk()
		b.Height = 200
		require.False(t, a.Equals(b))
	})
}

func TestOrdersEquals(t *testing.T) {
	addr := newTestAddressBytes(t)
	mk := func() *Orders {
		return &Orders{
			LockOrders: []*LockOrder{
				{
					OrderId:             []byte("order1"),
					ChainId:             1,
					BuyerReceiveAddress: addr,
					BuyerSendAddress:    addr,
					BuyerChainDeadline:  100,
				},
			},
			ResetOrders: [][]byte{[]byte("reset1")},
			CloseOrders: [][]byte{[]byte("close1")},
		}
	}

	t.Run("both nil", func(t *testing.T) {
		var a, b *Orders
		require.True(t, a.Equals(b))
	})

	t.Run("one nil", func(t *testing.T) {
		require.False(t, mk().Equals(nil))
	})

	t.Run("equal", func(t *testing.T) {
		require.True(t, mk().Equals(mk()))
	})

	t.Run("different close orders", func(t *testing.T) {
		a, b := mk(), mk()
		b.CloseOrders = [][]byte{[]byte("different")}
		require.False(t, a.Equals(b))
	})

	t.Run("different reset orders", func(t *testing.T) {
		a, b := mk(), mk()
		b.ResetOrders = [][]byte{[]byte("different")}
		require.False(t, a.Equals(b))
	})

	t.Run("different lock orders count", func(t *testing.T) {
		a, b := mk(), mk()
		b.LockOrders = nil
		require.False(t, a.Equals(b))
	})

	t.Run("different lock order content", func(t *testing.T) {
		a, b := mk(), mk()
		b.LockOrders[0].ChainId = 99
		require.False(t, a.Equals(b))
	})
}

func TestLockOrderEquals(t *testing.T) {
	addr := newTestAddressBytes(t)
	mk := func() *LockOrder {
		return &LockOrder{
			OrderId:             []byte("order1"),
			ChainId:             1,
			BuyerReceiveAddress: addr,
			BuyerSendAddress:    addr,
			BuyerChainDeadline:  100,
		}
	}

	t.Run("both nil", func(t *testing.T) {
		var a, b *LockOrder
		require.True(t, a.Equals(b))
	})

	t.Run("one nil", func(t *testing.T) {
		require.False(t, mk().Equals(nil))
	})

	t.Run("equal", func(t *testing.T) {
		require.True(t, mk().Equals(mk()))
	})

	t.Run("different receive address", func(t *testing.T) {
		a, b := mk(), mk()
		b.BuyerReceiveAddress = newTestAddressBytes(t, 1)
		require.False(t, a.Equals(b))
	})

	t.Run("different send address", func(t *testing.T) {
		a, b := mk(), mk()
		b.BuyerSendAddress = newTestAddressBytes(t, 1)
		require.False(t, a.Equals(b))
	})

	t.Run("different chain id", func(t *testing.T) {
		a, b := mk(), mk()
		b.ChainId = 99
		require.False(t, a.Equals(b))
	})

	t.Run("different order id", func(t *testing.T) {
		a, b := mk(), mk()
		b.OrderId = []byte("other")
		require.False(t, a.Equals(b))
	})

	t.Run("different deadline", func(t *testing.T) {
		a, b := mk(), mk()
		b.BuyerChainDeadline = 999
		require.False(t, a.Equals(b))
	})
}

func TestDexBatchEquals(t *testing.T) {
	addr := newTestAddressBytes(t)
	mk := func() *DexBatch {
		return &DexBatch{
			Committee:       1,
			LockedHeight:    100,
			TotalPoolPoints: 50,
			CounterPoolSize: 200,
			PoolSize:        300,
			Deposits: []*DexLiquidityDeposit{
				{Address: addr, Amount: 1000, OrderId: []byte("dep1")},
			},
			Withdrawals: []*DexLiquidityWithdraw{
				{Address: addr, Percent: 50, OrderId: []byte("wd1")},
			},
			Orders: []*DexLimitOrder{
				{Address: addr, AmountForSale: 100, RequestedAmount: 200, OrderId: []byte("ord1")},
			},
			Receipts: []uint64{1, 2, 3},
		}
	}

	t.Run("both nil", func(t *testing.T) {
		var a, b *DexBatch
		require.True(t, a.Equals(b))
	})

	t.Run("one nil", func(t *testing.T) {
		require.False(t, mk().Equals(nil))
	})

	t.Run("equal", func(t *testing.T) {
		require.True(t, mk().Equals(mk()))
	})

	t.Run("different committee", func(t *testing.T) {
		a, b := mk(), mk()
		b.Committee = 99
		require.False(t, a.Equals(b))
	})

	t.Run("different locked height", func(t *testing.T) {
		a, b := mk(), mk()
		b.LockedHeight = 999
		require.False(t, a.Equals(b))
	})

	t.Run("different total pool points", func(t *testing.T) {
		a, b := mk(), mk()
		b.TotalPoolPoints = 999
		require.False(t, a.Equals(b))
	})

	t.Run("different counter pool size", func(t *testing.T) {
		a, b := mk(), mk()
		b.CounterPoolSize = 999
		require.False(t, a.Equals(b))
	})

	t.Run("different pool size", func(t *testing.T) {
		a, b := mk(), mk()
		b.PoolSize = 999
		require.False(t, a.Equals(b))
	})

	t.Run("different deposits count", func(t *testing.T) {
		a, b := mk(), mk()
		b.Deposits = nil
		require.False(t, a.Equals(b))
	})

	t.Run("different deposit amount", func(t *testing.T) {
		a, b := mk(), mk()
		b.Deposits[0].Amount = 9999
		require.False(t, a.Equals(b))
	})

	t.Run("different deposit address", func(t *testing.T) {
		a, b := mk(), mk()
		b.Deposits[0].Address = newTestAddressBytes(t, 1)
		require.False(t, a.Equals(b))
	})

	t.Run("different deposit order id", func(t *testing.T) {
		a, b := mk(), mk()
		b.Deposits[0].OrderId = []byte("other")
		require.False(t, a.Equals(b))
	})

	t.Run("different withdrawals count", func(t *testing.T) {
		a, b := mk(), mk()
		b.Withdrawals = nil
		require.False(t, a.Equals(b))
	})

	t.Run("different withdrawal percent", func(t *testing.T) {
		a, b := mk(), mk()
		b.Withdrawals[0].Percent = 99
		require.False(t, a.Equals(b))
	})

	t.Run("different withdrawal address", func(t *testing.T) {
		a, b := mk(), mk()
		b.Withdrawals[0].Address = newTestAddressBytes(t, 1)
		require.False(t, a.Equals(b))
	})

	t.Run("different withdrawal order id", func(t *testing.T) {
		a, b := mk(), mk()
		b.Withdrawals[0].OrderId = []byte("other")
		require.False(t, a.Equals(b))
	})

	t.Run("different orders count", func(t *testing.T) {
		a, b := mk(), mk()
		b.Orders = nil
		require.False(t, a.Equals(b))
	})

	t.Run("different order amount for sale", func(t *testing.T) {
		a, b := mk(), mk()
		b.Orders[0].AmountForSale = 9999
		require.False(t, a.Equals(b))
	})

	t.Run("different order requested amount", func(t *testing.T) {
		a, b := mk(), mk()
		b.Orders[0].RequestedAmount = 9999
		require.False(t, a.Equals(b))
	})

	t.Run("different order address", func(t *testing.T) {
		a, b := mk(), mk()
		b.Orders[0].Address = newTestAddressBytes(t, 1)
		require.False(t, a.Equals(b))
	})

	t.Run("different order order id", func(t *testing.T) {
		a, b := mk(), mk()
		b.Orders[0].OrderId = []byte("other")
		require.False(t, a.Equals(b))
	})

	t.Run("different receipts", func(t *testing.T) {
		a, b := mk(), mk()
		b.Receipts = []uint64{9, 8, 7}
		require.False(t, a.Equals(b))
	})

	t.Run("different liveness fallback", func(t *testing.T) {
		a, b := mk(), mk()
		b.LivenessFallback = true
		require.False(t, a.Equals(b))
	})

	t.Run("pool points equality", func(t *testing.T) {
		a, b := mk(), mk()
		a.PoolPoints = []*PoolPoints{{Address: addr, Points: 10}}
		b.PoolPoints = []*PoolPoints{{Address: addr, Points: 10}}
		require.True(t, a.Equals(b))
	})

	t.Run("different pool points count", func(t *testing.T) {
		a, b := mk(), mk()
		a.PoolPoints = []*PoolPoints{{Address: addr, Points: 10}}
		require.False(t, a.Equals(b))
	})

	t.Run("different pool points value", func(t *testing.T) {
		a, b := mk(), mk()
		a.PoolPoints = []*PoolPoints{{Address: addr, Points: 10}}
		b.PoolPoints = []*PoolPoints{{Address: addr, Points: 99}}
		require.False(t, a.Equals(b))
	})

	t.Run("different pool points address", func(t *testing.T) {
		a, b := mk(), mk()
		a.PoolPoints = []*PoolPoints{{Address: addr, Points: 10}}
		b.PoolPoints = []*PoolPoints{{Address: newTestAddressBytes(t, 1), Points: 10}}
		require.False(t, a.Equals(b))
	})
}

func TestQuorumCertificateEqualPayloads(t *testing.T) {
	pk := newTestPublicKeyBytes(t)
	hash := crypto.Hash([]byte("test"))

	mk := func() *QuorumCertificate {
		return &QuorumCertificate{
			Header:      &View{Height: 1},
			ProposerKey: pk,
			BlockHash:   hash,
			ResultsHash: hash,
		}
	}

	t.Run("equal payloads", func(t *testing.T) {
		require.True(t, mk().EqualPayloads(mk()))
	})

	t.Run("nil receiver", func(t *testing.T) {
		var a *QuorumCertificate
		require.False(t, a.EqualPayloads(mk()))
	})

	t.Run("nil header", func(t *testing.T) {
		a := mk()
		a.Header = nil
		require.False(t, a.EqualPayloads(mk()))
	})

	t.Run("different height", func(t *testing.T) {
		a, b := mk(), mk()
		b.Header.Height = 99
		require.False(t, a.EqualPayloads(b))
	})

	t.Run("different proposer key", func(t *testing.T) {
		a, b := mk(), mk()
		b.ProposerKey = newTestPublicKeyBytes(t, 1)
		require.False(t, a.EqualPayloads(b))
	})

	t.Run("different block hash", func(t *testing.T) {
		a, b := mk(), mk()
		b.BlockHash = crypto.Hash([]byte("different"))
		require.False(t, a.EqualPayloads(b))
	})

	t.Run("different results hash", func(t *testing.T) {
		a, b := mk(), mk()
		b.ResultsHash = crypto.Hash([]byte("different"))
		require.False(t, a.EqualPayloads(b))
	})
}

func TestGetNonSignersCoverage(t *testing.T) {
	t.Run("nil certificate", func(t *testing.T) {
		var qc *QuorumCertificate
		_, _, err := qc.GetNonSigners(nil)
		require.Error(t, err)
	})

	t.Run("nil signature", func(t *testing.T) {
		qc := &QuorumCertificate{}
		_, _, err := qc.GetNonSigners(nil)
		require.Error(t, err)
	})
}

func TestCommitteeDataCombine(t *testing.T) {
	addr1 := newTestAddressBytes(t)
	addr2 := newTestAddressBytes(t, 1)

	t.Run("combine nil data", func(t *testing.T) {
		cd := &CommitteeData{
			PaymentPercents: []*PaymentPercents{
				{Address: addr1, Percent: 50, ChainId: 1},
			},
		}
		err := cd.Combine(nil, 1)
		require.NoError(t, err)
	})

	t.Run("combine with matching chain id", func(t *testing.T) {
		cd := &CommitteeData{
			PaymentPercents: []*PaymentPercents{
				{Address: addr1, Percent: 50, ChainId: 1},
			},
			NumberOfSamples: 1,
		}
		other := &CommitteeData{
			PaymentPercents: []*PaymentPercents{
				{Address: addr1, Percent: 30, ChainId: 1},
				{Address: addr2, Percent: 20, ChainId: 1},
			},
			ChainId:                2,
			LastRootHeightUpdated:  10,
			LastChainHeightUpdated: 20,
		}
		err := cd.Combine(other, 1)
		require.NoError(t, err)
		require.Equal(t, uint64(2), cd.NumberOfSamples)
		require.Equal(t, uint64(2), cd.ChainId)
		require.Equal(t, uint64(10), cd.LastRootHeightUpdated)
		require.Equal(t, uint64(20), cd.LastChainHeightUpdated)
		require.Len(t, cd.PaymentPercents, 2)
		require.Equal(t, uint64(80), cd.PaymentPercents[0].Percent)
		require.Equal(t, uint64(20), cd.PaymentPercents[1].Percent)
	})

	t.Run("ignores different chain id", func(t *testing.T) {
		cd := &CommitteeData{
			PaymentPercents: []*PaymentPercents{
				{Address: addr1, Percent: 50, ChainId: 1},
			},
		}
		other := &CommitteeData{
			PaymentPercents: []*PaymentPercents{
				{Address: addr2, Percent: 30, ChainId: 99},
			},
		}
		err := cd.Combine(other, 1)
		require.NoError(t, err)
		require.Len(t, cd.PaymentPercents, 1)
	})
}

func TestCommitteeDataAddPercents(t *testing.T) {
	addr := newTestAddressBytes(t)

	t.Run("zero percent is skipped", func(t *testing.T) {
		cd := &CommitteeData{}
		cd.addPercents(addr, 0, 1)
		require.Empty(t, cd.PaymentPercents)
	})

	t.Run("new address is appended", func(t *testing.T) {
		cd := &CommitteeData{}
		cd.addPercents(addr, 50, 1)
		require.Len(t, cd.PaymentPercents, 1)
		require.Equal(t, uint64(50), cd.PaymentPercents[0].Percent)
	})

	t.Run("existing address gets accumulated", func(t *testing.T) {
		cd := &CommitteeData{
			PaymentPercents: []*PaymentPercents{
				{Address: addr, Percent: 30, ChainId: 1},
			},
		}
		cd.addPercents(addr, 20, 1)
		require.Len(t, cd.PaymentPercents, 1)
		require.Equal(t, uint64(50), cd.PaymentPercents[0].Percent)
	})
}
