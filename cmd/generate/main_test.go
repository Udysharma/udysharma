package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAllValidXML(t *testing.T) {
	tmp := t.TempDir()
	if err := generateAll(tmp, defaultStats); err != nil {
		t.Fatalf("generateAll failed: %v", err)
	}

	count := 0
	for _, mode := range []string{"dark", "light"} {
		dir := filepath.Join(tmp, mode)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s) failed: %v", dir, err)
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".svg") {
				continue
			}
			count++
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatalf("ReadFile(%s) failed: %v", e.Name(), err)
			}
			var v any
			if err := xml.Unmarshal(data, &v); err != nil {
				t.Errorf("invalid XML in %s/%s: %v", mode, e.Name(), err)
			}
		}
	}

	if count != 54 {
		t.Fatalf("expected 54 SVG files, got %d", count)
	}
}

func TestComputeStreakAndCadence(t *testing.T) {
	m := computeStreakAndCadence(defaultStats)
	if m.LongestStreak <= 0 || m.BestDay <= 0 || m.AvgPerDay <= 0 {
		t.Fatalf("expected positive cadence metrics, got %+v", m)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("short", 10); got != "short" {
		t.Fatalf("unexpected truncate: %q", got)
	}
	if got := truncate("hello world example", 10); got != "hello w..." {
		t.Fatalf("unexpected truncate: %q", got)
	}
}
