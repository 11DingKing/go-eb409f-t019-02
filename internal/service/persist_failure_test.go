package service

import (
	"os"
	"path/filepath"
	"testing"

	"microgrid-dispatch/internal/config"
	"microgrid-dispatch/internal/domain"
)

// A state change that could not be persisted must be reported to the caller so
// the dispatch desk learns that the snapshot is stale.
func TestGridOperationReportsPersistenceFailure(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "var")
	cfg := config.Default()
	cfg.DataFile = filepath.Join(dataDir, "state.json")
	svc, err := New(cfg)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	// An external cleanup job removes the data directory while the service runs.
	if err := os.RemoveAll(dataDir); err != nil {
		t.Fatalf("remove data dir: %v", err)
	}

	if err := svc.TripLine(); err == nil {
		t.Fatal("TripLine reported success although the new state could not be persisted")
	}
	if _, statErr := os.Stat(cfg.DataFile); !os.IsNotExist(statErr) {
		t.Fatalf("snapshot file should not exist, stat error = %v", statErr)
	}
}

// Reporting an anomaly must behave the same way: no silent success.
func TestReportAnomalyReportsPersistenceFailure(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "var")
	cfg := config.Default()
	cfg.DataFile = filepath.Join(dataDir, "state.json")
	svc, err := New(cfg)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	if err := os.RemoveAll(dataDir); err != nil {
		t.Fatalf("remove data dir: %v", err)
	}

	if _, err := svc.ReportAnomaly("CABIN-01", "temperature high"); err == nil {
		t.Fatal("ReportAnomaly reported success although the new state could not be persisted")
	}
}

// The healthy path must keep working: a writable data file persists and reloads.
func TestPersistenceSucceedsOnWritableDataFile(t *testing.T) {
	cfg := config.Default()
	cfg.DataFile = filepath.Join(t.TempDir(), "var", "state.json")
	svc, err := New(cfg)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	if err := svc.TripLine(); err != nil {
		t.Fatalf("trip: %v", err)
	}
	reloaded, err := New(cfg)
	if err != nil {
		t.Fatalf("reopen service: %v", err)
	}
	if got := reloaded.State().Grid.State; got != domain.StateTripped {
		t.Fatalf("restored grid state = %s, want %s", got, domain.StateTripped)
	}
}
