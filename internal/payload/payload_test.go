package payload

import (
	"bytes"
	"testing"
)

func TestDelta(t *testing.T) {
	first := bytes.Repeat([]byte{22}, blockSize)
	second := bytes.Repeat([]byte{11}, blockSize)

	base := append(append([]byte{}, first...), second...)
	next := append(append(append([]byte{}, second...), first...), []byte("new tail")...)

	var (
		delta  bytes.Buffer
		output bytes.Buffer
	)

	err := Encode(bytes.NewReader(base), bytes.NewReader(next), &delta)
	if err != nil {
		t.Fatal(err)
	}

	if delta.Len() >= 100 {
		t.Fatal("matching blocks were not referenced")
	}

	err = Decode(bytes.NewReader(base), &delta, &output)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(output.Bytes(), next) {
		t.Fatal("incorrect output")
	}
}

func TestRejectTruncation(t *testing.T) {
	inputs := [][]byte{{0}, {0, 8, 0, 0, 0, 1}, {1, 20, 0, 0, 0, 0, 0}, {2, 1, 0, 0, 0}}

	for _, data := range inputs {
		if Decode(bytes.NewReader(nil), bytes.NewReader(data), &bytes.Buffer{}) == nil {
			t.Fatal("accepted", data)
		}
	}
}
