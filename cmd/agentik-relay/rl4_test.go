package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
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

// TestRL4_1_Race (R1): three runs at once over a door at 0.0.9, from sources
// at 0.1.0, 0.2.0 and 0.3.0 started in a turning order, end with the 0.3.0
// door, every one of 200 rounds; each run exits 0 silently and nothing is
// left beside the door. Three keep it near 20 s: under the lock the runs go
// one at a time.
func TestRL4_1_Race(t *testing.T) {
	dw1Copy(t)
	s := t.TempDir()
	var srcs []string
	for _, v := range []string{"0.1.0", "0.2.0", "0.3.0"} {
		srcs = append(srcs, dw1Door(t, s, "src-"+v, v, "# "+v+"\n"))
	}
	want := dw1Read(t, srcs[2])
	lower := 0
	for round := 0; round < 200; round++ {
		d := t.TempDir()
		door := dw1Door(t, d, "door", "0.0.9", "")
		cmds := make([]*exec.Cmd, len(srcs))
		outs := make([]bytes.Buffer, len(srcs))
		for i := range srcs {
			src := srcs[(i+round)%len(srcs)]
			cmds[i] = exec.Command("sh", dw1Script, src, door)
			cmds[i].Stdout, cmds[i].Stderr = &outs[i], &outs[i]
		}
		for _, c := range cmds {
			if err := c.Start(); err != nil {
				t.Fatal(err)
			}
		}
		for i, c := range cmds {
			if err := c.Wait(); err != nil || outs[i].Len() != 0 {
				t.Errorf("round %d, run %d: %v, output %q; want exit 0 and none", round, i, err, outs[i].String())
			}
		}
		if !bytes.Equal(dw1Read(t, door), want) {
			lower++
		}
		dw1Only(t, d, "door")
		if t.Failed() {
			break
		}
	}
	if lower != 0 {
		t.Errorf("%d of 200 rounds ended below 0.3.0; want none", lower)
	}
}

// rl4Lock makes the lock beside door, a link to target, and returns its path.
func rl4Lock(t *testing.T, door, target string) string {
	t.Helper()
	lock := door + ".install-door.lock"
	if err := os.Symlink(target, lock); err != nil {
		t.Fatal(err)
	}
	return lock
}

// rl4Age dates a link, not its target, two minutes back.
func rl4Age(t *testing.T, p string) {
	t.Helper()
	at := time.Now().Add(-2 * time.Minute).Format("200601021504.05")
	if out, err := exec.Command("touch", "-h", "-t", at, p).CombinedOutput(); err != nil {
		t.Fatalf("touch -h %s: %v, %s", p, err, out)
	}
}

// TestRL4_2_StaleLock (R1): a lock whose holder is gone, which names no
// pid, or which is over a minute old is taken, the door written and the
// lock gone, with a stale take folder too; a fresh lock of a live holder is
// waited for, the door untouched until it goes.
func TestRL4_2_StaleLock(t *testing.T) {
	dw1Copy(t)
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		t.Fatal(err)
	}
	live := strconv.Itoa(os.Getpid())
	for _, c := range []struct {
		name, target string
		aged, take   bool
	}{
		{"gone", strconv.Itoa(dead.ProcessState.Pid()), false, false},
		{"junk", "no-pid", false, false},
		{"aged", live, true, false},
		{"take", strconv.Itoa(dead.ProcessState.Pid()), false, true},
	} {
		d := t.TempDir()
		door := dw1Door(t, d, "door", "0.0.9", "")
		lock := rl4Lock(t, door, c.target)
		if c.aged {
			rl4Age(t, lock)
		}
		if c.take {
			if err := os.Mkdir(lock[:len(lock)-len("lock")]+"take", 0o755); err != nil {
				t.Fatal(err)
			}
			rl4Age(t, lock[:len(lock)-len("lock")]+"take")
		}
		cmd := exec.Command("sh", dw1Script, dw1Vendored, door)
		done := make(chan error, 1)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil || out.Len() != 0 {
				t.Errorf("%s lock: %v, output %q; want exit 0 and none", c.name, err, out.String())
			}
		case <-time.After(20 * time.Second):
			cmd.Process.Kill()
			<-done
			t.Errorf("%s lock: the run waited 20 s on it", c.name)
		}
		if !bytes.Equal(dw1Read(t, door), dw1Read(t, dw1Vendored)) {
			t.Errorf("%s lock: the door was not written", c.name)
		}
		dw1Only(t, d, "door")
	}

	d := t.TempDir()
	door := dw1Door(t, d, "door", "0.0.9", "")
	before := dw1Read(t, door)
	lock := rl4Lock(t, door, live)
	cmd := exec.Command("sh", dw1Script, dw1Vendored, door)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var ended error
	select {
	case ended = <-done:
		t.Errorf("a live holder's fresh lock: the run ended (%v) while it was held", ended)
		done <- ended
	case <-time.After(500 * time.Millisecond):
	}
	if !bytes.Equal(dw1Read(t, door), before) {
		t.Error("the door was written under a live holder's lock")
	}
	os.Remove(lock)
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("after the lock went: %v; want exit 0", err)
		}
	case <-time.After(20 * time.Second):
		cmd.Process.Kill()
		<-done
		t.Error("the run waited 20 s after the lock went")
	}
	if !bytes.Equal(dw1Read(t, door), dw1Read(t, dw1Vendored)) {
		t.Error("after the lock went the door was not written")
	}
	dw1Only(t, d, "door")
}
