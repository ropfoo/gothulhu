package portrait

import (
	"strings"
	"testing"
)

func TestTentacles(t *testing.T) {
	for i, path := range tentacles {
		if !strings.HasPrefix(path, "M") || strings.Count(path, "z") != 2 {
			t.Errorf("path %d should hold two closed shapes", i)
		}
	}
}
