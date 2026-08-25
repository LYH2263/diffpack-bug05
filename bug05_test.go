package diffpack_test

import (
	"testing"

	dp "github.com/LYH2263/go-diffpack"
)

func TestBug05_VerifyBundleIgnoresSize(t *testing.T) {
	p := newPacker(t)
	b := &dp.Bundle{
		BaseFingerprint: []byte{1, 2, 3},
		TargetSize:      99,
		Ops:             []dp.Op{{Kind: dp.OpInsert, Data: []byte("x")}},
	}
	if err := p.VerifyBundle(b); err == nil {
		t.Fatal("size mismatch must fail verify")
	}
}
