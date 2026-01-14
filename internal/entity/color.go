package entity

import "slices"

type Color string

var (
	Black Color= "black"
	White Color= "white"
)

var (
	validColors = []Color{Black, White}
)
func (c Color) Validate() bool {
	return slices.Contains(validColors, c)
}