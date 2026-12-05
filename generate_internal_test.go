package ogm

import (
	"errors"
	"testing"
)

// bytesOf returns a source of random bytes that hands out stream, in order, at
// most perCall bytes at a time, and fails the test when it runs out.
func bytesOf(t *testing.T, stream []byte, perCall int) func([]byte) (int, error) {
	t.Helper()
	return func(p []byte) (int, error) {
		if len(stream) == 0 {
			t.Fatal("the generator read past the end of the test's byte stream")
		}
		if perCall > len(p) {
			perCall = len(p)
		}
		n := copy(p[:perCall], stream)
		stream = stream[n:]
		return n, nil
	}
}

func TestGenerateUsesEveryAcceptedByteAndDropsTheRest(t *testing.T) {
	// A byte below 250 gives that byte modulo 10. The first ten give the base.
	ref, err := generate("", bytesOf(t, []byte{0, 249, 1, 248, 2, 247, 3, 246, 4, 245, 5}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := FromBase("0918273645"); ref != want {
		t.Errorf("got %q, want %q", ref, want)
	}

	// The six values from 250 on are dropped, however many there are in a row.
	ref, err = generate("", bytesOf(t, []byte{250, 251, 252, 253, 254, 255, 255, 250, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := FromBase("0123456789"); ref != want {
		t.Errorf("got %q, want %q", ref, want)
	}

	// A source that returns one byte at a time is read until the base is full.
	ref, err = generate("", bytesOf(t, []byte{7, 7, 7, 7, 7, 7, 7, 7, 7, 7}, 1))
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := FromBase("7777777777"); ref != want {
		t.Errorf("got %q, want %q", ref, want)
	}

	// A prefix is filled up, not replaced.
	ref, err = generate("0012", bytesOf(t, []byte{9, 9, 9, 9, 9, 9}, 3))
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := FromBase("0012999999"); ref != want {
		t.Errorf("got %q, want %q", ref, want)
	}

	// A full prefix is not read from at all.
	ref, err = generate("1234567890", bytesOf(t, nil, 32))
	if err != nil {
		t.Fatal(err)
	}
	if ref.String() != "+++123/4567/89002+++" {
		t.Errorf("got %q", ref)
	}
}

func TestGenerateStopsWhenTheSourceFails(t *testing.T) {
	failure := errors.New("no entropy")
	ref, err := generate("", func([]byte) (int, error) { return 0, failure })
	if !errors.Is(err, failure) {
		t.Fatalf("error = %v, want the source's", err)
	}
	if !ref.IsZero() {
		t.Errorf("returned %q with an error", ref)
	}
}
