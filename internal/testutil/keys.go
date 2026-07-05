package testutil

import (
	"testing"

	"github.com/canopy-network/canopy/lib/crypto"
	"github.com/stretchr/testify/require"
)

// TestKeys is a fixed set of deterministic private key hex strings used across test packages.
var TestKeys = []string{
	"01553a101301cd7019b78ffa1186842dd93923e563b8ae22e2ab33ae889b23ee",
	"1b6b244fbdf614acb5f0d00a2b56ffcbe2aa23dabd66365dffcd3f06491ae50a",
	"2ee868f74134032eacba191ca529115c64aa849ac121b75ca79b37420a623036",
	"3e3ab94c10159d63a12cb26aca4b0e76070a987d49dd10fc5f526031e05801da",
	"479839d3edbd0eefa60111db569ded6a1a642cc84781600f0594bd8d4a429319",
	"51eb5eb6eca0b47c8383652a6043aadc66ddbcbe240474d152f4d9a7439eae42",
	"637cb8e916bba4c1773ed34d89ebc4cb86e85c145aea5653a58de930590a2aa4",
	"7235e5757e6f52e6ae4f9e20726d9c514281e58e839e33a7f667167c524ff658",
}

// NewKeyGroup returns a deterministic KeyGroup for testing.
// Pass a variation index to select different keys from the fixed set.
func NewKeyGroup(t *testing.T, variation ...int) *crypto.KeyGroup {
	t.Helper()
	var (
		key crypto.PrivateKeyI
		err error
	)
	if len(variation) == 1 {
		key, err = crypto.StringToBLS12381PrivateKey(TestKeys[variation[0]])
	} else {
		key, err = crypto.StringToBLS12381PrivateKey(TestKeys[0])
	}
	require.NoError(t, err)
	return crypto.NewKeyGroup(key)
}

// NewKeyGroups returns multiple deterministic KeyGroups for testing.
func NewKeyGroups(t *testing.T, count int) (groups []*crypto.KeyGroup) {
	t.Helper()
	for i := 0; i < count; i++ {
		groups = append(groups, NewKeyGroup(t, i))
	}
	return
}

// NewAddress returns a deterministic address for testing.
func NewAddress(t *testing.T, variation ...int) crypto.AddressI {
	t.Helper()
	kg := NewKeyGroup(t, variation...)
	return kg.Address
}

// NewAddressBytes returns deterministic address bytes for testing.
func NewAddressBytes(t *testing.T, variation ...int) []byte {
	t.Helper()
	return NewAddress(t, variation...).Bytes()
}

// NewPublicKey returns a deterministic public key for testing.
func NewPublicKey(t *testing.T, variation ...int) crypto.PublicKeyI {
	t.Helper()
	kg := NewKeyGroup(t, variation...)
	return kg.PublicKey
}

// NewPublicKeyBytes returns deterministic public key bytes for testing.
func NewPublicKeyBytes(t *testing.T, variation ...int) []byte {
	t.Helper()
	return NewPublicKey(t, variation...).Bytes()
}
