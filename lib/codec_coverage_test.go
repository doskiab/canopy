package lib

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/anypb"
)

func TestMarshalAnyProtoJSON(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		result, err := MarshalAnyProtoJSON(nil)
		require.NoError(t, err)
		require.Nil(t, result)
	})

	t.Run("valid any", func(t *testing.T) {
		sig := &Signature{
			PublicKey: newTestPublicKeyBytes(t),
			Signature: newTestPublicKeyBytes(t),
		}
		a, e := NewAny(sig)
		require.NoError(t, e)

		result, err := MarshalAnyProtoJSON(a)
		require.NoError(t, err)
		require.NotEmpty(t, result)
	})
}

func TestAnyFromProtoJSON(t *testing.T) {
	t.Run("empty json", func(t *testing.T) {
		_, err := AnyFromProtoJSON(nil)
		require.Error(t, err)
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := AnyFromProtoJSON(json.RawMessage(`{invalid}`))
		require.Error(t, err)
	})

	t.Run("valid round-trip", func(t *testing.T) {
		sig := &Signature{
			PublicKey: newTestPublicKeyBytes(t),
			Signature: newTestPublicKeyBytes(t),
		}
		a, e := NewAny(sig)
		require.NoError(t, e)

		jsonBytes, err := MarshalAnyProtoJSON(a)
		require.NoError(t, err)

		got, e2 := AnyFromProtoJSON(jsonBytes)
		require.NoError(t, e2)
		require.NotNil(t, got)
		require.Contains(t, got.TypeUrl, "Signature")
	})
}

func TestMarshalAnypbJSON(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		result, err := MarshalAnypbJSON(nil)
		require.NoError(t, err)
		require.Nil(t, result)
	})

	t.Run("registered type", func(t *testing.T) {
		sig := &Signature{
			PublicKey: newTestPublicKeyBytes(t),
			Signature: newTestPublicKeyBytes(t),
		}
		a, e := NewAny(sig)
		require.NoError(t, e)

		result, err := MarshalAnypbJSON(a)
		require.NoError(t, err)
		require.NotEmpty(t, result)
	})

	t.Run("unknown type returns error", func(t *testing.T) {
		a := &anypb.Any{
			TypeUrl: "type.googleapis.com/unknown.FakeType",
			Value:   []byte{1, 2, 3},
		}
		_, err := MarshalAnypbJSON(a)
		require.Error(t, err)
	})
}

func TestPluginSchemaRegistry(t *testing.T) {
	t.Run("new registry", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		require.NotNil(t, r)
	})

	t.Run("find empty type url returns nil", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		require.Nil(t, r.FindMessageDescriptorForTypeURL(""))
	})

	t.Run("find empty message type returns nil", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		require.Nil(t, r.FindMessageDescriptorForMessageType(""))
	})

	t.Run("find non-existing type url returns nil", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		require.Nil(t, r.FindMessageDescriptorForTypeURL("type.googleapis.com/nonexistent"))
	})

	t.Run("find non-existing message type returns nil", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		require.Nil(t, r.FindMessageDescriptorForMessageType("nonexistent"))
	})

	t.Run("register nil config", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		err := r.Register(nil)
		require.NoError(t, err)
	})

	t.Run("register empty config", func(t *testing.T) {
		r := NewPluginSchemaRegistry()
		err := r.Register(&PluginConfig{})
		require.NoError(t, err)
	})
}
