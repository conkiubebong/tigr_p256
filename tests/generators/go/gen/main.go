// Generates tests/vectors/p256.txt with Go's crypto/ecdh and crypto/ecdsa.
// Run from tests/generators/go: go run ./gen > ../../vectors/p256.txt
// Lines (tab separated, hex):
//   pub     priv  uncompressed-public-key
//   ecdh    priv  peer-public-key  shared-x
//   verify  public-key  digest  r||s  1|0     (1 = Go says valid)
package main

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

type rng uint64

func (r *rng) next() byte {
	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return byte(*r >> 24)
}

func (r *rng) bytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = r.next()
	}
	return b
}

func h(b []byte) string { return hex.EncodeToString(b) }

func pad32(b *big.Int) []byte { out := make([]byte, 32); b.FillBytes(out); return out }

func main() {
	r := rng(0xfeedface12345678)
	curve := ecdh.P256()
	var privs []*ecdh.PrivateKey
	for len(privs) < 12 {
		k, err := curve.NewPrivateKey(r.bytes(32))
		if err != nil {
			continue
		}
		privs = append(privs, k)
		fmt.Printf("pub\t%s\t%s\n", h(k.Bytes()), h(k.PublicKey().Bytes()))
	}
	// small and edge scalars
	for _, hexk := range []string{"0000000000000000000000000000000000000000000000000000000000000001", "0000000000000000000000000000000000000000000000000000000000000002", "ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632550"} {
		raw, _ := hex.DecodeString(hexk)
		k, err := curve.NewPrivateKey(raw)
		if err == nil {
			privs = append(privs, k)
			fmt.Printf("pub\t%s\t%s\n", h(k.Bytes()), h(k.PublicKey().Bytes()))
		}
	}
	for i := 0; i < len(privs); i++ {
		for j := 0; j < 2; j++ {
			peer := privs[(i*5+j*3+1)%len(privs)]
			s, err := privs[i].ECDH(peer.PublicKey())
			if err != nil {
				panic(err)
			}
			fmt.Printf("ecdh\t%s\t%s\t%s\n", h(privs[i].Bytes()), h(peer.PublicKey().Bytes()), h(s))
		}
	}
	// ECDSA: Go signs with random nonces; Tigr must verify them.
	ec := elliptic.P256()
	for i := 0; i < 12; i++ {
		k, err := ecdsa.GenerateKey(ec, &fixedReader{rng: &r})
		if err != nil {
			panic(err)
		}
		pub := elliptic.Marshal(ec, k.X, k.Y)
		for _, ml := range []int{0, 5, 40} {
			msg := r.bytes(ml)
			d := sha256.Sum256(msg)
			sr, ss, err := ecdsa.Sign(&fixedReader{rng: &r}, k, d[:])
			if err != nil {
				panic(err)
			}
			sig := append(pad32(sr), pad32(ss)...)
			fmt.Printf("verify\t%s\t%s\t%s\t1\n", h(pub), h(d[:]), h(sig))
			// corrupted copies must be rejected
			bad := append([]byte{}, sig...)
			bad[int(r.next())%64] ^= 1 << (r.next() % 8)
			ok := ecdsa.Verify(&k.PublicKey, d[:], new(big.Int).SetBytes(bad[:32]), new(big.Int).SetBytes(bad[32:]))
			okInt := 0
			if ok {
				okInt = 1
			}
			fmt.Printf("verify\t%s\t%s\t%s\t%d\n", h(pub), h(d[:]), h(bad), okInt)
			d2 := sha256.Sum256(append(msg, 1))
			ok2 := ecdsa.Verify(&k.PublicKey, d2[:], sr, ss)
			ok2Int := 0
			if ok2 {
				ok2Int = 1
			}
			fmt.Printf("verify\t%s\t%s\t%s\t%d\n", h(pub), h(d2[:]), h(sig), ok2Int)
		}
	}
}

// fixedReader feeds the deterministic generator to crypto/ecdsa, which may mix
// in its own entropy: the vectors only need to be valid, not reproducible.
type fixedReader struct{ rng *rng }

func (f *fixedReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = f.rng.next()
	}
	return len(p), nil
}
