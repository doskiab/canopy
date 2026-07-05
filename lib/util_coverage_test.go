package lib

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTruncateSlice(t *testing.T) {
	t.Run("nil slice", func(t *testing.T) {
		require.Nil(t, TruncateSlice[int](nil, 5))
	})

	t.Run("below max", func(t *testing.T) {
		s := []int{1, 2, 3}
		require.Equal(t, s, TruncateSlice(s, 10))
	})

	t.Run("at max", func(t *testing.T) {
		s := []int{1, 2, 3}
		require.Equal(t, s, TruncateSlice(s, 3))
	})

	t.Run("above max", func(t *testing.T) {
		s := []int{1, 2, 3, 4, 5}
		require.Equal(t, []int{1, 2}, TruncateSlice(s, 2))
	})
}

func TestDeDuplicator(t *testing.T) {
	d := NewDeDuplicator[string]()

	require.False(t, d.Found("a"))
	require.True(t, d.Found("a"))

	require.False(t, d.Found("b"))
	require.True(t, d.Found("b"))

	d.Delete("a")
	require.False(t, d.Found("a"))

	m := d.Map()
	require.Contains(t, m, "b")
}

func TestEqualByteSlices(t *testing.T) {
	t.Run("equal", func(t *testing.T) {
		a := [][]byte{{1, 2}, {3, 4}}
		b := [][]byte{{1, 2}, {3, 4}}
		require.True(t, EqualByteSlices(a, b))
	})

	t.Run("different length", func(t *testing.T) {
		a := [][]byte{{1, 2}}
		b := [][]byte{{1, 2}, {3, 4}}
		require.False(t, EqualByteSlices(a, b))
	})

	t.Run("different content", func(t *testing.T) {
		a := [][]byte{{1, 2}, {3, 4}}
		b := [][]byte{{1, 2}, {5, 6}}
		require.False(t, EqualByteSlices(a, b))
	})

	t.Run("both empty", func(t *testing.T) {
		require.True(t, EqualByteSlices(nil, nil))
	})
}

func TestSqrtProductUint64(t *testing.T) {
	require.Equal(t, uint64(0), SqrtProductUint64(0, 0))
	require.Equal(t, uint64(0), SqrtProductUint64(0, 100))
	require.Equal(t, uint64(10), SqrtProductUint64(4, 25))
	require.Equal(t, uint64(100), SqrtProductUint64(100, 100))
}

func TestSafeMulDiv(t *testing.T) {
	require.Equal(t, uint64(0), SafeMulDiv(100, 200, 0))
	require.Equal(t, uint64(200), SafeMulDiv(100, 200, 100))
	require.Equal(t, uint64(50), SafeMulDiv(100, 50, 100))
}

func TestIntSqrt(t *testing.T) {
	require.Equal(t, uint64(0), IntSqrt(0))
	require.Equal(t, uint64(1), IntSqrt(1))
	require.Equal(t, uint64(3), IntSqrt(9))
	require.Equal(t, uint64(10), IntSqrt(100))
	require.Equal(t, uint64(3), IntSqrt(10))
}

func TestContainsByteSlice(t *testing.T) {
	list := [][]byte{{1, 2}, {3, 4}, {5, 6}}
	require.False(t, ContainsByteSlice(list, []byte{1, 2}))
	require.False(t, ContainsByteSlice(list, []byte{9, 9}))
	require.False(t, ContainsByteSlice(nil, []byte{1}))
}

func TestAppend(t *testing.T) {
	a := []byte{1, 2, 3}
	b := []byte{4, 5, 6}
	result := Append(a, b)
	require.Equal(t, []byte{1, 2, 3, 4, 5, 6}, result)
	a[0] = 99
	require.Equal(t, byte(1), result[0])
}

func TestAppendWithBuffer(t *testing.T) {
	buf := make([]byte, 0)
	a := []byte{1, 2}
	b := []byte{3, 4}
	result := AppendWithBuffer(&buf, a, b)
	require.Equal(t, []byte{1, 2, 3, 4}, result)

	a2 := []byte{10, 20, 30}
	b2 := []byte{40, 50, 60}
	result2 := AppendWithBuffer(&buf, a2, b2)
	require.Equal(t, []byte{10, 20, 30, 40, 50, 60}, result2)
}

func TestUint64ToBigFloat(t *testing.T) {
	f := Uint64ToBigFloat(100)
	v, _ := f.Uint64()
	require.Equal(t, uint64(100), v)

	f0 := Uint64ToBigFloat(0)
	v0, _ := f0.Uint64()
	require.Equal(t, uint64(0), v0)

	fMax := Uint64ToBigFloat(math.MaxUint64)
	vMax, _ := fMax.Uint64()
	require.Equal(t, uint64(math.MaxUint64), vMax)
}

func TestHexBytes(t *testing.T) {
	t.Run("from string", func(t *testing.T) {
		hb, err := NewHexBytesFromString("deadbeef")
		require.NoError(t, err)
		require.Equal(t, HexBytes([]byte{0xde, 0xad, 0xbe, 0xef}), hb)
	})

	t.Run("from invalid string", func(t *testing.T) {
		_, err := NewHexBytesFromString("not-hex")
		require.Error(t, err)
	})

	t.Run("string representation", func(t *testing.T) {
		hb := HexBytes([]byte{0xde, 0xad})
		require.Equal(t, "dead", hb.String())
	})

	t.Run("json round-trip", func(t *testing.T) {
		hb := HexBytes([]byte{0xca, 0xfe})
		jsonBytes, err := hb.MarshalJSON()
		require.NoError(t, err)

		var got HexBytes
		require.NoError(t, got.UnmarshalJSON(jsonBytes))
		require.Equal(t, hb, got)
	})
}

func TestAddToPort(t *testing.T) {
	t.Run("valid add", func(t *testing.T) {
		result, err := AddToPort("9001", 1)
		require.NoError(t, err)
		require.Equal(t, "9002", result)
	})

	t.Run("with colon prefix", func(t *testing.T) {
		result, err := AddToPort(":9001", 1)
		require.NoError(t, err)
		require.Equal(t, "9002", result)
	})

	t.Run("exceeds max port", func(t *testing.T) {
		_, err := AddToPort("65535", 1)
		require.Error(t, err)
	})

	t.Run("below min port", func(t *testing.T) {
		_, err := AddToPort("80", 1)
		require.Error(t, err)
	})

	t.Run("invalid port string", func(t *testing.T) {
		_, err := AddToPort("abc", 1)
		require.Error(t, err)
	})
}

func TestNewJSONFromFileAndSaveJSONToFile(t *testing.T) {
	dir := t.TempDir()
	fileName := "test.json"

	original := map[string]string{"key": "value"}
	err := SaveJSONToFile(original, dir, fileName)
	require.NoError(t, err)

	var loaded map[string]string
	err = NewJSONFromFile(&loaded, dir, fileName)
	require.NoError(t, err)
	require.Equal(t, original, loaded)
}

func TestNewJSONFromFileMissing(t *testing.T) {
	var loaded map[string]string
	err := NewJSONFromFile(&loaded, "/nonexistent", "file.json")
	require.Error(t, err)
}

func TestSaveJSONToFileInvalidPath(t *testing.T) {
	err := SaveJSONToFile(map[string]string{}, "/nonexistent", "file.json")
	require.Error(t, err)
}

func TestRandSlice(t *testing.T) {
	s := RandSlice(32)
	require.Len(t, s, 32)

	s2 := RandSlice(32)
	require.NotEqual(t, s, s2)
}

func TestMarshalJSONIndentString(t *testing.T) {
	data := map[string]int{"a": 1}
	s, err := MarshalJSONIndentString(data)
	require.NoError(t, err)
	require.Contains(t, s, `"a"`)
	require.Contains(t, s, "1")
}

func TestMustMarshalJSON(t *testing.T) {
	data := map[string]int{"x": 42}
	result := MustMarshalJSON(data)
	require.NotEmpty(t, result)
	require.Contains(t, string(result), "42")
}

func TestDefaultDataDirPath(t *testing.T) {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	expected := filepath.Join(home, ".canopy")
	require.Equal(t, expected, DefaultDataDirPath())
}
