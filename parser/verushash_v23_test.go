package parser

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// VRSC mainnet headers from getblock (verbosity 0), paired with daemon
// display hashes (verbosity 1). Include both work and stake blocks.
func TestVerusHashV23Activation(t *testing.T) {
	const activation = 4350703
	data, err := os.ReadFile("../testdata/verushash_v23_headers.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Height int
		Hash   string
		Header string
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	hashes := make(map[int][]byte)
	for i, s := range samples {
		if i > 0 && s.Height <= samples[i-1].Height {
			t.Fatalf("headers must be ordered by increasing height, got %d after %d", s.Height, samples[i-1].Height)
		}
		raw, err := hex.DecodeString(s.Header)
		if err != nil {
			t.Fatalf("height %d: %v", s.Height, err)
		}
		hdr := NewBlockHeader()
		rest, err := hdr.ParseFromSlice(raw)
		if err != nil || len(rest) != 0 {
			t.Fatalf("height %d: parse error %v, %d bytes left", s.Height, err, len(rest))
		}
		version := byte(8)
		if s.Height >= activation {
			version = 9
		}
		if len(hdr.Solution) == 0 || hdr.Solution[0] != version {
			t.Fatalf("height %d: expected solution version %d", s.Height, version)
		}
		if got := hex.EncodeToString(hdr.GetDisplayHash()); got != s.Hash {
			t.Errorf("height %d: display hash %s, want %s", s.Height, got, s.Hash)
		}
		wire := hdr.GetEncodableHash()
		if hex.EncodeToString(Reverse(wire)) != s.Hash {
			t.Errorf("height %d: wrong wire hash %x", s.Height, wire)
		}
		// The cache compares the preceding computed hash to the child's wire bytes.
		if prev, ok := hashes[s.Height-1]; ok && !bytes.Equal(prev, hdr.HashPrevBlock) {
			t.Errorf("height %d: previous hash does not match parent", s.Height)
		}
		hashes[s.Height] = wire
	}
	for h := activation - 1; h <= activation+1; h++ {
		if _, ok := hashes[h]; !ok {
			t.Errorf("missing activation fixture at height %d", h)
		}
	}
}
