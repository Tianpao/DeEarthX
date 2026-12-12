package dearth

import (
	"os"
	"path/filepath"
	"testing"

	"dex/backend/dearth/types"
)

func TestFilterProgress(t *testing.T) {
	for _, withMod := range []bool{false, true} {
		dir := t.TempDir()
		if withMod {
			if err := os.WriteFile(filepath.Join(dir, "test.jar"), []byte("test"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		last, calls := -1, 0
		filtered, moved, err := NewModFilterService(dir, filepath.Join(dir, ".clientmod"), types.FilterConfig{}).FilterWithProgress(func(p FilterProgress) {
			if p.Total != 100 || p.Current < last || p.Current > 100 || p.ModName == "" {
				t.Errorf("invalid progress: %+v, previous=%d", p, last)
			}
			last = p.Current
			calls++
		})
		if err != nil || filtered != 0 || moved != 0 || last != 100 || calls < 3 {
			t.Fatalf("filter result: %d %d %v, progress %d (%d calls)", filtered, moved, err, last, calls)
		}
	}
}
