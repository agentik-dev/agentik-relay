package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// rl4Unrunnable runs the script over a door at mode, whose version is
// theirs, and wants it either written (exit 0, the source's bytes at 0755)
// or said (exit 1, one stderr line naming the door, nothing on stdout, the
// door's bytes and mode unchanged): never exit 0 with the door unrunnable.
// It returns the exit code.
func rl4Unrunnable(t *testing.T, d, name, theirs string, mode os.FileMode) int {
	t.Helper()
	door := dw1Door(t, d, name, theirs, "")
	before := dw1Read(t, door)
	if err := os.Chmod(door, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(door, 0o644) })
	out, errOut, code := dw1Run(t, dw1Vendored, door)
	fi, err := os.Lstat(door)
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(door, 0o644)
	after := dw1Read(t, door)
	switch {
	case code == 0:
		if out != "" || errOut != "" || !bytes.Equal(after, dw1Read(t, dw1Vendored)) || fi.Mode().Perm() != 0o755 {
			t.Errorf("over %s at %v: exit 0, stdout %q, stderr %q, mode %v; exit 0 wants the source's bytes at 0755, no output", name, mode, out, errOut, fi.Mode().Perm())
		}
	case code == 1:
		if out != "" || strings.Count(errOut, "\n") != 1 || !strings.Contains(errOut, door) || !bytes.Equal(after, before) || fi.Mode().Perm() != mode {
			t.Errorf("over %s at %v: exit 1, stdout %q, stderr %q, mode %v; exit 1 wants one stderr line naming the door, the door untouched", name, mode, out, errOut, fi.Mode().Perm())
		}
	default:
		t.Errorf("over %s at %v: exit %d, stdout %q, stderr %q; want 0 or 1", name, mode, code, out, errOut)
	}
	return code
}

// TestRL4_4_Mode0000 (R3): a door at mode 0000 that holds a VERSION= line,
// older or newer, is read and written, or the script says it could not read
// it and exits 1; a newer door this user cannot run is said too. As a user
// who is not root each of the three is said.
func TestRL4_4_Mode0000(t *testing.T) {
	dw1Copy(t)
	d := t.TempDir()
	codes := []int{
		rl4Unrunnable(t, d, "old", "0.0.9", 0),
		rl4Unrunnable(t, d, "new", "0.4.0", 0),
		rl4Unrunnable(t, d, "plain", "0.4.0", 0o644),
	}
	if os.Geteuid() != 0 && (codes[0] != 1 || codes[1] != 1 || codes[2] != 1) {
		t.Errorf("exits %v; want 1 1 1 for a user who is not root", codes)
	}
	dw1Only(t, d, "new", "old", "plain")
}

// rl4Path puts bin first on the command's PATH.
func rl4Path(bin string) func(*exec.Cmd) {
	return func(c *exec.Cmd) {
		c.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
}

// TestRL4_5_Signal (R4): the signal probe. An mv on PATH sends the script
// (its parent) HUP, INT or TERM and moves nothing, so the signal lands after
// the temp file is written and before the move: the script exits 128 plus
// the signal's number, the door untouched, and nothing beside it, no
// <DEST>.install-door.<pid> and no lock.
func TestRL4_5_Signal(t *testing.T) {
	dw1Copy(t)
	for _, c := range []struct {
		sig  string
		code int
	}{{"HUP", 129}, {"INT", 130}, {"TERM", 143}} {
		d := t.TempDir()
		bin := t.TempDir()
		shim := "#!/bin/sh\nkill -" + c.sig + " $PPID\nexit 1\n"
		if err := os.WriteFile(filepath.Join(bin, "mv"), []byte(shim), 0o755); err != nil {
			t.Fatal(err)
		}
		door := dw1Door(t, d, "door", "0.0.9", "")
		before := dw1Read(t, door)
		out, errOut, code := dw1Run(t, dw1Vendored, door, rl4Path(bin))
		if code != c.code || out != "" || errOut != "" {
			t.Errorf("%s between the write and the mv: exit %d, stdout %q, stderr %q; want %d and no output", c.sig, code, out, errOut, c.code)
		}
		if !bytes.Equal(dw1Read(t, door), before) {
			t.Errorf("%s: the door changed", c.sig)
		}
		dw1Only(t, d, "door")
	}
}
