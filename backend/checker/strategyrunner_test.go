package checker

import (
	"testing"

	checkerutils "dex/backend/checker/utils"
)

func TestConsensusAllows(t *testing.T) {
	// Modrinth says dual, Mcmod says dual -> CurseForge vetoed (the geckolib case).
	assertConsensus(t, "geckolib", map[string]checkerutils.SideVerdict{"geckolib": checkerutils.VerdictServer},
		map[string]checkerutils.SideVerdict{"geckolib": checkerutils.VerdictServer}, false)

	// Both corroborators silent -> trust CurseForge.
	assertConsensus(t, "a", nil, nil, true)

	// Both corroborators say client -> agree, keep.
	assertConsensus(t, "oculus",
		map[string]checkerutils.SideVerdict{"oculus": checkerutils.VerdictClient},
		map[string]checkerutils.SideVerdict{"oculus": checkerutils.VerdictClient}, true)

	// One corroborator says client, other silent -> keep.
	assertConsensus(t, "b",
		map[string]checkerutils.SideVerdict{"b": checkerutils.VerdictClient}, nil, true)

	// One corroborator says dual, other silent -> veto.
	assertConsensus(t, "c",
		map[string]checkerutils.SideVerdict{"c": checkerutils.VerdictServer}, nil, false)

	// One says client, other says dual -> veto.
	assertConsensus(t, "d",
		map[string]checkerutils.SideVerdict{"d": checkerutils.VerdictClient},
		map[string]checkerutils.SideVerdict{"d": checkerutils.VerdictServer}, false)
}

func assertConsensus(t *testing.T, filename string, modrinth, mcmod map[string]checkerutils.SideVerdict, want bool) {
	t.Helper()
	if got := consensusAllows(filename, modrinth, mcmod); got != want {
		t.Errorf("consensusAllows(%q) = %v, want %v", filename, got, want)
	}
}

func TestMergeVerdicts(t *testing.T) {
	// Server in any source wins over Client.
	got := mergeVerdicts(
		map[string]checkerutils.SideVerdict{"a": checkerutils.VerdictClient, "b": checkerutils.VerdictClient},
		map[string]checkerutils.SideVerdict{"a": checkerutils.VerdictServer, "c": checkerutils.VerdictClient},
	)
	if got["a"] != checkerutils.VerdictServer {
		t.Errorf("a = %v, want Server", got["a"])
	}
	if got["b"] != checkerutils.VerdictClient {
		t.Errorf("b = %v, want Client", got["b"])
	}
	if got["c"] != checkerutils.VerdictClient {
		t.Errorf("c = %v, want Client", got["c"])
	}
}
