package store

import (
	"os"
	"path/filepath"
	"testing"

	"microgrid-dispatch/internal/domain"
)

// A snapshot that cannot be written must be reported to the caller, otherwise
// state changes are silently lost.
func TestCommitReportsWriteFailure(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "var")
	path := filepath.Join(dataDir, "state.json")
	st, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := st.Commit(State{Stations: []domain.Station{{ID: "S1"}}}); err != nil {
		t.Fatalf("first commit: %v", err)
	}

	// An external cleanup job removes the data directory underneath the store.
	if err := os.RemoveAll(dataDir); err != nil {
		t.Fatalf("remove data dir: %v", err)
	}

	if err := st.Commit(State{Stations: []domain.Station{{ID: "S2"}}}); err == nil {
		t.Fatal("Commit reported success although the snapshot could not be written")
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("snapshot file should not exist, stat error = %v", statErr)
	}
}

// The success path must stay quiet and must not keep scratch files around.
func TestCommitSuccessReportsNoErrorAndLeavesNoTempFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	st, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := st.Commit(State{Stations: []domain.Station{{ID: "S1", Voltage: 35}}}); err != nil {
		t.Fatalf("commit: %v", err)
	}
	loaded, err := st.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(loaded.Stations) != 1 || loaded.Stations[0].ID != "S1" || loaded.Stations[0].Voltage != 35 {
		t.Fatalf("loaded stations = %+v, want exactly S1/35kV", loaded.Stations)
	}
	if _, statErr := os.Stat(path + ".tmp"); !os.IsNotExist(statErr) {
		t.Fatalf("temp file left behind, stat error = %v", statErr)
	}
}
