package tmpl

import "github.com/ropfoo/gothulhu/internal/model"

type statRow struct {
	Name  string
	Short string
	Value int
	// Used for hard and extreme rolls, rounded down
	Half  int
	Fifth int
}

func characterStats(s model.Stats) []statRow {
	rows := []statRow{
		{Name: "Strength", Short: "STR", Value: s.STR},
		{Name: "Dexterity", Short: "DEX", Value: s.DEX},
		{Name: "Constitution", Short: "CON", Value: s.CON},
		{Name: "Size", Short: "SIZ", Value: s.SIZ},
		{Name: "Intelligence", Short: "INT", Value: s.INT},
		{Name: "Wisdom", Short: "WIS", Value: s.WIS},
		{Name: "Charisma", Short: "CHA", Value: s.CHA},
	}
	for i := range rows {
		rows[i].Half = rows[i].Value / 2
		rows[i].Fifth = rows[i].Value / 5
	}
	return rows
}
