package shapes

import (
	"math"
	"testing"
)

func TestTriangle345(t *testing.T) {
	tr := Triangle{SideA: 3, SideB: 4, SideC: 5}
	if math.Abs(tr.Area()-6) > 1e-9 {
		t.Errorf("area = %v, want 6", tr.Area())
	}
	if math.Abs(tr.Perimeter()-12) > 1e-9 {
		t.Errorf("perimeter = %v, want 12", tr.Perimeter())
	}
}
