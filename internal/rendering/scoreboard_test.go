package rendering

import (
	"reflect"
	"strings"
	"testing"

	puntobanco "github.com/adequatica/punto-banco-golango/internal/punto_banco"
)

func TestBeadPlateRecordsOutcomesInColumnOrder(t *testing.T) {
	tests := []struct {
		name     string
		outcomes []puntobanco.BetType
		cells    []beadPlateCell
	}{
		{
			name: "first banker win",
			outcomes: []puntobanco.BetType{
				puntobanco.BancoBanker,
			},
			cells: []beadPlateCell{{row: 0, column: 0, outcome: puntobanco.BancoBanker}},
		},
		{
			name: "first player win",
			outcomes: []puntobanco.BetType{
				puntobanco.PuntoPlayer,
			},
			cells: []beadPlateCell{{row: 0, column: 0, outcome: puntobanco.PuntoPlayer}},
		},
		{
			name: "first tie",
			outcomes: []puntobanco.BetType{
				puntobanco.EgaliteTie,
			},
			cells: []beadPlateCell{{row: 0, column: 0, outcome: puntobanco.EgaliteTie}},
		},
		{
			name:     "six completed rounds fill first column",
			outcomes: repeatedOutcome(puntobanco.BancoBanker, BeadPlateRows),
			cells: []beadPlateCell{
				{row: 0, column: 0, outcome: puntobanco.BancoBanker},
				{row: 5, column: 0, outcome: puntobanco.BancoBanker},
				{row: 0, column: 1, outcome: ""},
			},
		},
		{
			name: "seventh completed round starts next column",
			outcomes: append(
				repeatedOutcome(puntobanco.BancoBanker, BeadPlateRows),
				puntobanco.PuntoPlayer,
			),
			cells: []beadPlateCell{
				{row: 5, column: 0, outcome: puntobanco.BancoBanker},
				{row: 0, column: 1, outcome: puntobanco.PuntoPlayer},
			},
		},
		{
			name:     "consecutive ties each occupy a cell",
			outcomes: repeatedOutcome(puntobanco.EgaliteTie, 3),
			cells: []beadPlateCell{
				{row: 0, column: 0, outcome: puntobanco.EgaliteTie},
				{row: 1, column: 0, outcome: puntobanco.EgaliteTie},
				{row: 2, column: 0, outcome: puntobanco.EgaliteTie},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plate := NewBeadPlate()
			for _, outcome := range tt.outcomes {
				plate.RecordOutcome(outcome)
			}

			for _, cell := range tt.cells {
				if got := plate.Cell(cell.row, cell.column); got != cell.outcome {
					t.Errorf("Cell(%d, %d) = %q, want %q", cell.row, cell.column, got, cell.outcome)
				}
			}
		})
	}
}

func TestBeadPlateEmptyAndReset(t *testing.T) {
	plate := NewBeadPlate()
	assertEmptyBeadPlate(t, plate)

	plate.RecordOutcome(puntobanco.BancoBanker)
	plate.Reset()
	assertEmptyBeadPlate(t, plate)
}

func TestBeadPlateOverflow(t *testing.T) {
	plate := NewBeadPlate()
	outcomes := make([]puntobanco.BetType, 79)
	for i := range outcomes {
		outcomes[i] = beadPlateOutcome(i)
	}

	for _, outcome := range outcomes[:BeadPlateRows*BeadPlateColumns] {
		plate.RecordOutcome(outcome)
	}

	if got := len(plate.VisibleOutcomes()); got != BeadPlateRows*BeadPlateColumns {
		t.Fatalf("72 completed rounds should occupy 72 cells, got %d", got)
	}
	for row := 0; row < BeadPlateRows; row++ {
		for column := 0; column < BeadPlateColumns; column++ {
			if plate.Cell(row, column) == "" {
				t.Fatalf("Cell(%d, %d) should be occupied after 72 rounds", row, column)
			}
		}
	}

	plate.RecordOutcome(outcomes[72])
	if got, want := plate.VisibleOutcomes(), outcomes[BeadPlateRows:73]; !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes after round 73 = %v, want %v", got, want)
	}
	if got := plate.Cell(0, BeadPlateColumns-1); got != outcomes[72] {
		t.Errorf("round 73 cell = %q, want %q", got, outcomes[72])
	}
	if got := plate.Cell(1, BeadPlateColumns-1); got != "" {
		t.Errorf("second cell of the new column = %q, want empty", got)
	}

	for _, outcome := range outcomes[73:78] {
		plate.RecordOutcome(outcome)
	}
	if got, want := plate.VisibleOutcomes(), outcomes[BeadPlateRows:78]; !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes after round 78 = %v, want %v", got, want)
	}
	if got := len(plate.VisibleOutcomes()); got != BeadPlateRows*BeadPlateColumns {
		t.Errorf("78 completed rounds should fill all visible cells, got %d outcomes", got)
	}

	plate.RecordOutcome(outcomes[78])
	if got, want := plate.VisibleOutcomes(), outcomes[BeadPlateRows*2:79]; !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes after round 79 = %v, want %v", got, want)
	}
	if got := plate.Cell(0, BeadPlateColumns-1); got != outcomes[78] {
		t.Errorf("round 79 cell = %q, want %q", got, outcomes[78])
	}
}

func TestRenderBeadPlate(t *testing.T) {
	plate := NewBeadPlate()
	plate.RecordOutcome(puntobanco.BancoBanker)
	plate.RecordOutcome(puntobanco.PuntoPlayer)
	plate.RecordOutcome(puntobanco.EgaliteTie)

	result := RenderBeadPlate(&plate)
	for _, want := range []string{"Bead Plate scoreboard", "B", "P", "T", "punto (player)", "banko (banker)", "tie"} {
		if !strings.Contains(result, want) {
			t.Errorf("RenderBeadPlate() should contain %q", want)
		}
	}
	if got, want := strings.Count(result, "-"), BeadPlateRows*BeadPlateColumns-3; got != want {
		t.Errorf("RenderBeadPlate() empty markers = %d, want %d", got, want)
	}
}

type beadPlateCell struct {
	row     int
	column  int
	outcome puntobanco.BetType
}

func repeatedOutcome(outcome puntobanco.BetType, count int) []puntobanco.BetType {
	outcomes := make([]puntobanco.BetType, count)
	for i := range outcomes {
		outcomes[i] = outcome
	}
	return outcomes
}

func beadPlateOutcome(index int) puntobanco.BetType {
	switch index % 3 {
	case 0:
		return puntobanco.BancoBanker
	case 1:
		return puntobanco.PuntoPlayer
	default:
		return puntobanco.EgaliteTie
	}
}

func assertEmptyBeadPlate(t *testing.T, plate BeadPlate) {
	t.Helper()
	for row := 0; row < BeadPlateRows; row++ {
		for column := 0; column < BeadPlateColumns; column++ {
			if got := plate.Cell(row, column); got != "" {
				t.Errorf("Cell(%d, %d) = %q, want empty", row, column, got)
			}
		}
	}
}
