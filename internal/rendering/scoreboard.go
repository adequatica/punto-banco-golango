package rendering

import (
	"strings"

	puntobanco "github.com/adequatica/punto-banco-golango/internal/punto_banco"
	"github.com/charmbracelet/lipgloss"
)

const (
	BeadPlateRows    = 6
	BeadPlateColumns = 12
)

var (
	blueStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("4")) // Blue
	beadPlateTitleStyle = lipgloss.NewStyle().Bold(true)
)

type BeadPlate struct {
	cells      [BeadPlateRows][BeadPlateColumns]puntobanco.BetType
	nextRow    int
	nextColumn int
}

func NewBeadPlate() BeadPlate {
	return BeadPlate{}
}

// RecordOutcome adds one completed round to the plate. Unknown outcome types
// are ignored so that an empty or invalid result cannot occupy a cell.
func (b *BeadPlate) RecordOutcome(outcome puntobanco.BetType) {
	if !isBeadPlateOutcome(outcome) {
		return
	}

	if b.nextColumn == BeadPlateColumns {
		b.shiftColumnsLeft()
		b.nextColumn = BeadPlateColumns - 1
		b.nextRow = 0
	}

	b.cells[b.nextRow][b.nextColumn] = outcome
	b.nextRow++

	if b.nextRow == BeadPlateRows {
		b.nextRow = 0
		b.nextColumn++
	}
}

// Reset removes all outcomes from the visible plate.
func (b *BeadPlate) Reset() {
	*b = BeadPlate{}
}

// Cell returns the outcome shown at a zero-based row and column.
// The zero value represents an empty cell.
func (b BeadPlate) Cell(row, column int) puntobanco.BetType {
	if row < 0 || row >= BeadPlateRows || column < 0 || column >= BeadPlateColumns {
		return ""
	}

	return b.cells[row][column]
}

// VisibleOutcomes returns a copy of the occupied cells in chronological order.
func (b BeadPlate) VisibleOutcomes() []puntobanco.BetType {
	outcomes := make([]puntobanco.BetType, 0, BeadPlateRows*BeadPlateColumns)
	for column := 0; column < BeadPlateColumns; column++ {
		for row := 0; row < BeadPlateRows; row++ {
			if outcome := b.cells[row][column]; outcome != "" {
				outcomes = append(outcomes, outcome)
			}
		}
	}

	return outcomes
}

func (b *BeadPlate) shiftColumnsLeft() {
	for column := 0; column < BeadPlateColumns-1; column++ {
		for row := 0; row < BeadPlateRows; row++ {
			b.cells[row][column] = b.cells[row][column+1]
		}
	}

	for row := 0; row < BeadPlateRows; row++ {
		b.cells[row][BeadPlateColumns-1] = ""
	}
}

func isBeadPlateOutcome(outcome puntobanco.BetType) bool {
	switch outcome {
	case puntobanco.BancoBanker, puntobanco.PuntoPlayer, puntobanco.EgaliteTie:
		return true
	default:
		return false
	}
}

// RenderBeadPlate renders the static six-by-twelve Bead Plate table.
// Symbols remain B, P, and T when terminal colors are unavailable.
func RenderBeadPlate(plate *BeadPlate) string {
	var value BeadPlate
	if plate != nil {
		value = *plate
	}

	var result strings.Builder
	result.WriteString(beadPlateTitleStyle.Render("Bead Plate scoreboard"))
	result.WriteByte('\n')
	result.WriteString(beadPlateBorder("┌", "┬", "┐"))
	result.WriteByte('\n')

	for row := 0; row < BeadPlateRows; row++ {
		result.WriteString("│")
		for column := 0; column < BeadPlateColumns; column++ {
			result.WriteString(" ")
			result.WriteString(renderBeadPlateOutcome(value.Cell(row, column)))
			result.WriteString(" │")
		}
		result.WriteByte('\n')

		if row < BeadPlateRows-1 {
			result.WriteString(beadPlateBorder("├", "┼", "┤"))
			result.WriteByte('\n')
		}
	}

	result.WriteString(beadPlateBorder("└", "┴", "┘"))
	result.WriteString("\n")
	result.WriteString(renderBeadPlateOutcome(puntobanco.PuntoPlayer))
	result.WriteString(" — punto (player), ")
	result.WriteString(renderBeadPlateOutcome(puntobanco.BancoBanker))
	result.WriteString(" — banko (banker), ")
	result.WriteString(renderBeadPlateOutcome(puntobanco.EgaliteTie))
	result.WriteString(" — tie")
	return baseStyle.Render(result.String())
}

func beadPlateBorder(left, middle, right string) string {
	return left + strings.Repeat("───"+middle, BeadPlateColumns-1) + "───" + right
}

func renderBeadPlateOutcome(outcome puntobanco.BetType) string {
	switch outcome {
	case puntobanco.BancoBanker:
		return redStyle.Render("B")
	case puntobanco.PuntoPlayer:
		return blueStyle.Render("P")
	case puntobanco.EgaliteTie:
		return greenStyle.Render("T")
	default:
		return "-"
	}
}
