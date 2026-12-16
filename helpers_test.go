package proxyhat

import "testing"

func TestGB(t *testing.T) {
	if GB(1) != 1_000_000_000 {
		t.Fatalf("GB(1) = %d", GB(1))
	}
	if GB(5) != 5_000_000_000 {
		t.Fatalf("GB(5) = %d", GB(5))
	}
	if GB(100) != 100_000_000_000 { // overflows int32, must not wrap
		t.Fatalf("GB(100) = %d", GB(100))
	}
}
