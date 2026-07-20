package geodata

import "ReGeocodeCN/internal/model"

type Bounds struct {
	MinLat float64
	MaxLat float64
	MinLng float64
	MaxLng float64
}

func NewBounds() Bounds {
	return Bounds{
		MinLat: 90,
		MaxLat: -90,
		MinLng: 180,
		MaxLng: -180,
	}
}

func (b *Bounds) Extend(point model.Point) {
	if point.Lat < b.MinLat {
		b.MinLat = point.Lat
	}
	if point.Lat > b.MaxLat {
		b.MaxLat = point.Lat
	}
	if point.Lng < b.MinLng {
		b.MinLng = point.Lng
	}
	if point.Lng > b.MaxLng {
		b.MaxLng = point.Lng
	}
}

func (b Bounds) Contains(point model.Point) bool {
	return point.Lat >= b.MinLat && point.Lat <= b.MaxLat && point.Lng >= b.MinLng && point.Lng <= b.MaxLng
}

type Polygon struct {
	Points []model.Point
	Bounds Bounds
}

func (p Polygon) Contains(point model.Point) bool {
	if len(p.Points) < 3 || !p.Bounds.Contains(point) {
		return false
	}
	inside := false
	j := len(p.Points) - 1
	for i := 0; i < len(p.Points); i++ {
		pi := p.Points[i]
		pj := p.Points[j]
		intersects := ((pi.Lat > point.Lat) != (pj.Lat > point.Lat)) &&
			(point.Lng < (pj.Lng-pi.Lng)*(point.Lat-pi.Lat)/(pj.Lat-pi.Lat)+pi.Lng)
		if intersects {
			inside = !inside
		}
		j = i
	}
	return inside
}

type Region struct {
	Level      string
	ParentCode string
	Code       string
	Name       string
	Polygons   []Polygon
	Bounds     Bounds
}

func (r *Region) Contains(point model.Point) bool {
	if !r.Bounds.Contains(point) {
		return false
	}
	for _, polygon := range r.Polygons {
		if polygon.Contains(point) {
			return true
		}
	}
	return false
}
