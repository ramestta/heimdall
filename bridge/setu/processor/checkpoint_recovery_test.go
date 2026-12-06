package processor

import (
	"errors"
	"testing"
)

func TestRecoveryCheckpointBounds(t *testing.T) {
	cases := []struct {
		name                string
		start, latest, want uint64
		held                bool
	}{
		{"recovered head behind Polygon", 37709488, 37611446, 0, true},
		{"last committed block only", 37709488, 37709487, 0, true},
		{"first available block", 37709488, 37709488, 1, false},
		{"normal max checkpoint range", 37709488, 37710511, 1024, false},
		{"genesis", 0, 255, 256, false},
		{"overflow", 0, ^uint64(0), 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkpointBlockDiff(c.start, c.latest)
			if c.held {
				if !errors.Is(err, errChildBehindCheckpoint) {
					t.Fatalf("expected recovery hold, got %v", err)
				}
			} else if err != nil || got != c.want {
				t.Fatalf("got %d,%v; want %d", got, err, c.want)
			}
		})
	}
}
