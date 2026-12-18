package shapes

import "testing"

func TestTriangle345(t *testing.T) {
	tr := Triangle{SideA: 3, SideB: 4, SideC: 5}
	if got := tr.Area(); got != 6 {
		t.Errorf("area = %v, want 6", got)
	}
	if got := tr.Perimeter(); got != 12 {
		t.Errorf("perimeter = %v, want 12", got)
	}
}
