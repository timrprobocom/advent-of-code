package tools

type Point struct {
	X int
	Y int
}

func (pt Point) Add(p2 Point) Point {
	return Point{pt.X + p2.X, pt.Y + p2.Y}
}

func (pt Point) Addi(dx int, dy int) Point {
	return Point{pt.X + dx, pt.Y + dy}
}

func (pt Point) Sub(p2 Point) Point {
	return Point{pt.X - p2.X, pt.Y - p2.Y}
}

func (pt Point) Left() Point {
	return Point{pt.Y, -pt.X}
}

func (pt Point) Right() Point {
	return Point{-pt.Y, pt.X}
}

func (pt Point) Back() Point {
	return Point{-pt.X, -pt.Y}
}

func (pt Point) ScaleBy(factor int) Point {
	return Point{pt.X*factor, pt.Y*factor}
}

func Mandist(pt1, pt2 Point) int {
	return AbsInt(pt1.X-pt2.X) + AbsInt(pt1.Y-pt2.Y)
}

func (pt Point) InRange(width int, height int) bool {
	return Between(0, pt.X, width) && Between(0, pt.Y, height)
}

func Span( points []Point ) (int,int,int,int) {
	minx := points[0].X
	maxx := points[0].X
	miny := points[0].Y
	maxy := points[0].Y
	for _,pt := range points {
		minx = min(minx, pt.X)
		maxx = max(maxx, pt.X)
		miny = min(miny, pt.Y)
		maxy = max(maxy, pt.Y)
	}
	return minx,maxx,miny,maxy
}
