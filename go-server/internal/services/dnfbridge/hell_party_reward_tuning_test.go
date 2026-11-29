package dnfbridge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHellPartyRewardTuningDefaults(t *testing.T) {
	t.Setenv(hellPartyRewardRouteEnv, "")
	if hellPartyRewardForceStandardRoute() {
		t.Fatal("empty route must keep the native PVF path")
	}
	t.Setenv(hellPartyRewardRouteEnv, "standard")
	if !hellPartyRewardForceStandardRoute() {
		t.Fatal("standard route must force the configurable path")
	}
	t.Setenv(hellPartyRewardRouteEnv, "vendor")
	if hellPartyRewardForceStandardRoute() {
		t.Fatal("unknown route must keep the native PVF path")
	}
}

func TestHellPartyRewardChanceScale(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scale.txt")
	saved := hellPartyRewardScaleFile
	hellPartyRewardScaleFile = path
	t.Cleanup(func() { hellPartyRewardScaleFile = saved })

	t.Setenv(hellPartyRewardScaleEnv, "")
	if got := hellPartyRewardChanceScale(); got != 1 {
		t.Fatalf("missing file must scale 1, got %d", got)
	}
	if err := os.WriteFile(path, []byte("10\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := hellPartyRewardChanceScale(); got != 10 {
		t.Fatalf("file scale = %d, want 10", got)
	}
	if err := os.WriteFile(path, []byte("not-a-number\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := hellPartyRewardChanceScale(); got != 1 {
		t.Fatalf("invalid content must fall back to 1, got %d", got)
	}
	if err := os.WriteFile(path, []byte("5000\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := hellPartyRewardChanceScale(); got != hellPartyRewardScaleMax {
		t.Fatalf("scale must clamp to %d, got %d", hellPartyRewardScaleMax, got)
	}
}
