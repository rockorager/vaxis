package ui

import (
	"strings"

	"go.rockorager.dev/vaxis"
)

// tabWidth matches the number of spaces vaxis.Characters expands a tab into.
const tabWidth = 8

// vaxisCharacters splits s into characters. Unlike vaxis.Characters, it keeps a
// tab as one character so text offsets and edited values match s.
func vaxisCharacters(s string) []Character {
	head, rest, found := strings.Cut(s, "\t")
	chars := vaxis.Characters(head)
	for found {
		chars = append(chars, Character{Grapheme: "\t", Width: tabWidth})
		head, rest, found = strings.Cut(rest, "\t")
		chars = append(chars, vaxis.Characters(head)...)
	}
	return chars
}

func vaxisEncodeCells(cells []Cell) string {
	return vaxis.EncodeCells(cells)
}
