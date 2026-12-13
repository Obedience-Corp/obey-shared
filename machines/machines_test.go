package machines

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestLoadContractFixtureMatchesCamp(t *testing.T) {
	f, err := Load(filepath.Join("testdata", "contract-v1.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if f.Version != 1 || len(f.Machines) != 2 {
		t.Fatalf("decode = %+v, want version 1 and 2 machines", f)
	}
	want := Machine{ID: "devbox", Label: "Dev Box", Host: "devbox.tailnet.ts.net",
		AuthMethod: AuthSSHAgent, SSHUser: "lance", IdentityFile: "~/.ssh/id_ed25519"}
	if f.Machines[0] != want {
		t.Fatalf("devbox = %+v, want %+v", f.Machines[0], want)
	}
	if f.Machines[1].AuthMethod != AuthTailscaleSSH || f.Machines[1].SSHUser != "" {
		t.Fatalf("buildbox = %+v", f.Machines[1])
	}
}

func TestLoadMissingFileIsEmptyRegistry(t *testing.T) {
	f, err := Load(filepath.Join("testdata", "does-not-exist", "machines.yaml"))
	if err != nil {
		t.Fatalf("Load(missing) error = %v", err)
	}
	if f == nil || f.Version != CurrentVersion || len(f.Machines) != 0 {
		t.Fatalf("Load(missing) = %+v, want empty version-%d file", f, CurrentVersion)
	}
}

func TestLoadMalformedFileIsAnError(t *testing.T) {
	if _, err := Load(filepath.Join("testdata", "malformed.yaml")); err == nil {
		t.Fatal("Load(malformed) returned nil error")
	}
}

func TestLoadDirectoryIsAReadError(t *testing.T) {
	if _, err := Load("testdata"); err == nil {
		t.Fatal("Load(directory) returned nil error")
	}
}

func TestLookup(t *testing.T) {
	f, err := Load(filepath.Join("testdata", "contract-v1.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, id := range []string{LocalMachineID, ""} {
		if m, isLocal, found := f.Lookup(id); m != nil || !isLocal || !found {
			t.Fatalf("Lookup(%q) = (%v, %v, %v), want (nil, true, true)", id, m, isLocal, found)
		}
	}
	if m, isLocal, found := f.Lookup("devbox"); !found || isLocal || m == nil || m.Host != "devbox.tailnet.ts.net" {
		t.Fatalf("Lookup(devbox) = (%v, %v, %v)", m, isLocal, found)
	}
	if m, isLocal, found := f.Lookup("nope"); m != nil || isLocal || found {
		t.Fatalf("Lookup(nope) = (%v, %v, %v), want (nil, false, false)", m, isLocal, found)
	}
}

func TestDefaultPathPrecedence(t *testing.T) {
	t.Setenv(EnvMachinesPath, "")
	t.Setenv("XDG_CONFIG_HOME", "/xdg-unit-only")
	if got, _ := DefaultPath(); got != "/xdg-unit-only/obey/machines.yaml" {
		t.Fatalf("XDG path = %q", got)
	}
	t.Setenv(EnvMachinesPath, "/explicit/machines.yaml")
	if got, _ := DefaultPath(); got != "/explicit/machines.yaml" {
		t.Fatalf("override path = %q", got)
	}
	t.Setenv(EnvMachinesPath, "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home-unit-only")
	if got, _ := DefaultPath(); got != "/home-unit-only/.obey/machines.yaml" {
		t.Fatalf("home path = %q", got)
	}
}

func TestDefaultPathNoHomeIsAnError(t *testing.T) {
	t.Setenv(EnvMachinesPath, "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	got, err := DefaultPath()
	if !errors.Is(err, ErrNoHome) || got != "" {
		t.Fatalf("DefaultPath() = (%q, %v), want (\"\", ErrNoHome)", got, err)
	}
}

func TestDefaultPathBlankHomeIsAnError(t *testing.T) {
	t.Setenv(EnvMachinesPath, "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "  ")
	t.Setenv("USERPROFILE", "  ")
	got, err := DefaultPath()
	if !errors.Is(err, ErrNoHome) || got != "" {
		t.Fatalf("DefaultPath() = (%q, %v), want (\"\", ErrNoHome)", got, err)
	}
}
