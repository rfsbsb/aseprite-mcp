package tools_test

import (
	"testing"

	"github.com/rfsbsb/aseprite-mcp/tools"
)

// TestBresenham exercises the exported Bresenham line algorithm.
func TestBresenham(t *testing.T) {
	cases := []struct {
		name           string
		x0, y0, x1, y1 int
		wantFirst      [2]int
		wantLast       [2]int
		wantMinLen     int
	}{
		{
			name: "horizontal line right",
			x0:   0, y0: 0, x1: 4, y1: 0,
			wantFirst:  [2]int{0, 0},
			wantLast:   [2]int{4, 0},
			wantMinLen: 5,
		},
		{
			name: "vertical line down",
			x0:   0, y0: 0, x1: 0, y1: 3,
			wantFirst:  [2]int{0, 0},
			wantLast:   [2]int{0, 3},
			wantMinLen: 4,
		},
		{
			name: "diagonal",
			x0:   0, y0: 0, x1: 3, y1: 3,
			wantFirst:  [2]int{0, 0},
			wantLast:   [2]int{3, 3},
			wantMinLen: 4,
		},
		{
			name: "single point (same start and end)",
			x0:   5, y0: 5, x1: 5, y1: 5,
			wantFirst:  [2]int{5, 5},
			wantLast:   [2]int{5, 5},
			wantMinLen: 1,
		},
		{
			name: "line going left",
			x0:   4, y0: 0, x1: 0, y1: 0,
			wantFirst:  [2]int{4, 0},
			wantLast:   [2]int{0, 0},
			wantMinLen: 5,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pts := tools.Bresenham(tc.x0, tc.y0, tc.x1, tc.y1)
			if len(pts) < tc.wantMinLen {
				t.Errorf("got %d points, want at least %d", len(pts), tc.wantMinLen)
			}
			if pts[0] != tc.wantFirst {
				t.Errorf("first point = %v, want %v", pts[0], tc.wantFirst)
			}
			if pts[len(pts)-1] != tc.wantLast {
				t.Errorf("last point = %v, want %v", pts[len(pts)-1], tc.wantLast)
			}
		})
	}
}

// TestBresenhamNoDuplicates verifies there are no duplicate pixels in a straight line.
func TestBresenhamNoDuplicates(t *testing.T) {
	pts := tools.Bresenham(0, 0, 10, 0)
	seen := map[[2]int]bool{}
	for _, p := range pts {
		if seen[p] {
			t.Errorf("duplicate pixel in line: %v", p)
		}
		seen[p] = true
	}
}

// TestEllipsePixels_OutlineContainsBoundingCorners verifies that the ellipse
// outline passes near the bounding box edges.
func TestEllipsePixels_OutlineContainsBoundingCorners(t *testing.T) {
	// A 10x10 bounding box circle centred at (5,5)
	pts := tools.EllipsePixels(0, 0, 10, 10, false)
	if len(pts) == 0 {
		t.Fatal("expected non-empty ellipse pixel list")
	}

	// The topmost and bottommost points should be near cy ± ry
	minY, maxY := pts[0][1], pts[0][1]
	for _, p := range pts {
		if p[1] < minY {
			minY = p[1]
		}
		if p[1] > maxY {
			maxY = p[1]
		}
	}
	// Centre Y = 5, radius Y = 5 → expect points from ~0 to ~10
	if minY > 2 {
		t.Errorf("expected ellipse to reach near top of bounding box, minY=%d", minY)
	}
	if maxY < 8 {
		t.Errorf("expected ellipse to reach near bottom of bounding box, maxY=%d", maxY)
	}
}

// TestEllipsePixels_FilledHasMorePixelsThanOutline verifies that a filled
// ellipse contains more pixels than the outline of the same size.
func TestEllipsePixels_FilledHasMorePixelsThanOutline(t *testing.T) {
	outline := tools.EllipsePixels(0, 0, 20, 20, false)
	filled := tools.EllipsePixels(0, 0, 20, 20, true)

	if len(filled) <= len(outline) {
		t.Errorf("filled (%d pixels) should have more pixels than outline (%d pixels)", len(filled), len(outline))
	}
}

// TestEllipsePixels_SmallDegenerate verifies that a 1x1 "ellipse" produces at least one pixel.
func TestEllipsePixels_SmallDegenerate(t *testing.T) {
	pts := tools.EllipsePixels(5, 5, 1, 1, false)
	if len(pts) == 0 {
		t.Error("expected at least one pixel for degenerate 1x1 ellipse")
	}
}
