package metrics

import (
	"testing"
	"time"
)

func TestRead(t *testing.T) {
	m := Read()
	if _, err := time.Parse(time.RFC3339, m.Time); err != nil {
		t.Fatal(err)
	}
	if m.Goroutines < 1 || m.AllocMB <= 0 {
		t.Fatalf("invalid metrics: %+v", m)
	}
}
