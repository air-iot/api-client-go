package config

import (
	"os"
	"strings"
	"sync"
	"testing"
)

func TestDefaultProjectID(t *testing.T) {
	original := DefaultProjectID()
	t.Cleanup(ResetDefaultProjectID)
	want := strings.TrimSpace(os.Getenv("DEFAULT_PROJECT_ID"))
	if want == "" {
		want = "default"
	}
	if original != want {
		t.Fatalf("startup default = %q, want %q", original, want)
	}
	SetDefaultProjectID("  iot  ")
	SetDefaultProjectID(" 	")
	if got := ResolveProjectID(""); got != "iot" {
		t.Fatalf("default = %q", got)
	}
	if got := ResolveProjectID("explicit"); got != "explicit" {
		t.Fatalf("explicit project = %q", got)
	}
}

func TestConcurrentDefaultProjectID(t *testing.T) {
	t.Cleanup(ResetDefaultProjectID)
	var wg sync.WaitGroup
	for _, id := range []string{"one", "two", "three"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				SetDefaultProjectID(id)
				if ResolveProjectID("") == "" {
					t.Error("empty project")
				}
			}
		}()
	}
	wg.Wait()
}
