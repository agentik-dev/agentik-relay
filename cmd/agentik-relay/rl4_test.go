package main

import (
	"testing"
)

// The RL4 tests (packet design/packets/rl4-door-race.md) run
// scripts/install-door with sh over made-up doors in a temp dir, through
// DW1R's helpers. None builds or runs a relay binary, and none runs make
// install.

// TestRL4_3_Integers (R2): each part compares as an integer, however long:
// 0.0.9007199254740993 is above 0.0.9007199254740992, which floating point
// reads as equal; a leading zero changes nothing.
func TestRL4_3_Integers(t *testing.T) {
	dw1Copy(t)
	d := t.TempDir()
	s := t.TempDir()
	dw1Written(t, dw1Door(t, s, "hi", "0.0.9007199254740993", ""), dw1Door(t, d, "lo", "0.0.9007199254740992", ""))
	dw1Kept(t, dw1Door(t, s, "lo", "0.0.9007199254740992", ""), dw1Door(t, d, "hi", "0.0.9007199254740993", ""), "")
	dw1Written(t, dw1Door(t, s, "long", "1.0.18446744073709551617", ""), dw1Door(t, d, "long", "1.0.18446744073709551616", ""))
	dw1Written(t, dw1Door(t, s, "ten", "0.0.010", ""), dw1Door(t, d, "nine", "0.0.9", ""))
	dw1Kept(t, dw1Door(t, s, "zero", "0.0.09", ""), dw1Door(t, d, "same", "0.0.9", ""), "")
	dw1Only(t, d, "hi", "lo", "long", "nine", "same")
}
