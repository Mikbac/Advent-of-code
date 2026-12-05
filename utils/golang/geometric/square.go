package geometric

import "sort"

func IsAxisSquare(p1, p2, p3, p4 [2]int) bool {
	pts := [4][2]int{p1, p2, p3, p4}

	sort.Slice(pts[:], func(i, j int) bool {
		if pts[i][0] != pts[j][0] {
			return pts[i][0] < pts[j][0]
		}
		return pts[i][1] < pts[j][1]
	})

	sideY := pts[1][1] - pts[0][1]
	sideX := pts[2][0] - pts[0][0]

	return sideX > 0 &&
		sideX == sideY &&
		pts[0][0] == pts[1][0] &&
		pts[2][0] == pts[3][0] &&
		pts[0][1] == pts[2][1] &&
		pts[1][1] == pts[3][1]
}

func IsAxisOrRotatedSquare(p1, p2, p3, p4 [2]int) bool {
	dists := []int{
		distSq(p1, p2),
		distSq(p1, p3),
		distSq(p1, p4),
		distSq(p2, p3),
		distSq(p2, p4),
		distSq(p3, p4),
	}

	sort.Ints(dists)

	return dists[0] > 0 &&
		dists[0] == dists[1] &&
		dists[1] == dists[2] &&
		dists[2] == dists[3] &&
		dists[4] == dists[5] &&
		dists[4] == 2*dists[0]
}

func distSq(p1, p2 [2]int) int {
	dx := p1[0] - p2[0]
	dy := p1[1] - p2[1]
	return dx*dx + dy*dy
}
