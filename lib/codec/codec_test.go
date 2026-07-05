package codec

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

var cdc = Protobuf{}

func TestProtobuf(t *testing.T) {
	v := &Test{I: 1}
	bz, err := cdc.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err = cdc.Unmarshal(bz, v); err != nil {
		t.Fatal(err)
	}
}

func TestProtobufToAnyFromAny(t *testing.T) {
	original := &Test{I: 42}
	a, err := cdc.ToAny(original)
	require.NoError(t, err)
	require.NotNil(t, a)
	require.Contains(t, a.TypeUrl, "Test")

	msg, err := cdc.FromAny(a)
	require.NoError(t, err)
	require.NotNil(t, msg)

	got, ok := msg.(*Test)
	require.True(t, ok)
	require.Equal(t, uint64(42), got.I)
}

func TestGetRawProtoField(t *testing.T) {
	tests := []struct {
		name        string
		msg         proto.Message
		fieldNumber int
		expectErr   bool
	}{
		{
			name:        "extract existing field",
			msg:         &Test{I: 99},
			fieldNumber: 1,
			expectErr:   false,
		},
		{
			name:        "field not found",
			msg:         &Test{I: 99},
			fieldNumber: 999,
			expectErr:   true,
		},
		{
			name:        "empty bytes",
			msg:         &Test{I: 0},
			fieldNumber: 1,
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bz, err := proto.Marshal(tt.msg)
			require.NoError(t, err)

			result, err := GetRawProtoField(bz, tt.fieldNumber)
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.NotEmpty(t, result)
			}
		})
	}

	t.Run("invalid proto bytes", func(t *testing.T) {
		_, err := GetRawProtoField([]byte{0xFF, 0xFF}, 1)
		require.Error(t, err)
	})
}

func TestNullifyProtoField(t *testing.T) {
	t.Run("removes target field", func(t *testing.T) {
		original := &Test{I: 123}
		bz, err := proto.Marshal(original)
		require.NoError(t, err)
		require.NotEmpty(t, bz)

		nullified, err := NullifyProtoField(bz, 1)
		require.NoError(t, err)

		got := &Test{}
		require.NoError(t, proto.Unmarshal(nullified, got))
		require.Equal(t, uint64(0), got.I)
	})

	t.Run("non-existent field leaves bytes unchanged", func(t *testing.T) {
		original := &Test{I: 456}
		bz, err := proto.Marshal(original)
		require.NoError(t, err)

		nullified, err := NullifyProtoField(bz, 999)
		require.NoError(t, err)

		got := &Test{}
		require.NoError(t, proto.Unmarshal(nullified, got))
		require.Equal(t, uint64(456), got.I)
	})

	t.Run("invalid proto bytes", func(t *testing.T) {
		_, err := NullifyProtoField([]byte{0xFF, 0xFF}, 1)
		require.Error(t, err)
	})

	t.Run("empty bytes returns empty", func(t *testing.T) {
		nullified, err := NullifyProtoField([]byte{}, 1)
		require.NoError(t, err)
		require.Empty(t, nullified)
	})
}
