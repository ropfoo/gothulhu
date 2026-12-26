package tmpl

import (
	"testing"

	"github.com/ropfoo/gothulhu/internal/model"
)

func TestCharacterStats(t *testing.T) {
	rows := characterStats(model.Stats{STR: 71, DEX: 2, CON: 3, SIZ: 4, INT: 5, WIS: 6, CHA: 7})

	want := []statRow{
		{"Strength", "STR", 71, 35, 14},
		{"Dexterity", "DEX", 2, 1, 0},
		{"Constitution", "CON", 3, 1, 0},
		{"Size", "SIZ", 4, 2, 0},
		{"Intelligence", "INT", 5, 2, 1},
		{"Wisdom", "WIS", 6, 3, 1},
		{"Charisma", "CHA", 7, 3, 1},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, rows[i], want[i])
		}
	}
}
