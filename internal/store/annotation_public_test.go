package store_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"ingestqc/internal/store"
)

func TestArchivedItemsExcludesOtherStatuses(t *testing.T) {
	s, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	s.MarkArchived("A-ARCHIVED", "BATCH-1", "hash")
	s.MarkFailed("A-FAILED", "BATCH-1")
	s.MarkManualReview("A-REVIEW", "BATCH-1")
	if got, want := s.ArchivedItems(), []string{"A-ARCHIVED"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("archived items = %v, want %v", got, want)
	}
}
