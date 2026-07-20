package geodata

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type GeoName struct {
	Name       string
	AllNames   string
	Country    string
	Latitude   float64
	Longitude  float64
	Point3D    [3]float64
	MajorPlace bool
}

func LoadGeoNames(path string, majorOnly bool) ([]*GeoName, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open geonames file %q: %w", path, err)
	}
	defer file.Close()

	var places []*GeoName
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		place, err := parseGeoName(line)
		if err != nil {
			return nil, err
		}
		if majorOnly && !place.MajorPlace {
			continue
		}
		places = append(places, place)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan geonames file %q: %w", path, err)
	}
	return places, nil
}

func parseGeoName(line string) (*GeoName, error) {
	fields := strings.Split(line, "\t")
	if len(fields) < 9 {
		return nil, fmt.Errorf("invalid geonames row with %d fields", len(fields))
	}
	lat, err := parseFloat(fields[4])
	if err != nil {
		return nil, fmt.Errorf("parse geoname latitude %q: %w", fields[4], err)
	}
	lng, err := parseFloat(fields[5])
	if err != nil {
		return nil, fmt.Errorf("parse geoname longitude %q: %w", fields[5], err)
	}

	place := &GeoName{
		Name:       fields[1],
		AllNames:   fields[3],
		Country:    fields[8],
		Latitude:   lat,
		Longitude:  lng,
		MajorPlace: fields[6] == "P",
	}
	place.Point3D = toCartesian(lat, lng)
	return place, nil
}

func parseFloat(text string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(text), 64)
}

func toCartesian(lat, lng float64) [3]float64 {
	latRad := lat * math.Pi / 180.0
	lngRad := lng * math.Pi / 180.0
	return [3]float64{
		math.Cos(latRad) * math.Cos(lngRad),
		math.Cos(latRad) * math.Sin(lngRad),
		math.Sin(latRad),
	}
}

type KDTree struct {
	root *kdNode
}

type kdNode struct {
	place *GeoName
	axis  int
	left  *kdNode
	right *kdNode
}

func NewKDTree(places []*GeoName) *KDTree {
	nodes := append([]*GeoName(nil), places...)
	return &KDTree{root: buildKDTree(nodes, 0)}
}

func buildKDTree(places []*GeoName, depth int) *kdNode {
	if len(places) == 0 {
		return nil
	}
	axis := depth % 3
	sort.Slice(places, func(i, j int) bool {
		return places[i].Point3D[axis] < places[j].Point3D[axis]
	})
	mid := len(places) / 2
	return &kdNode{
		place: places[mid],
		axis:  axis,
		left:  buildKDTree(places[:mid], depth+1),
		right: buildKDTree(places[mid+1:], depth+1),
	}
}

func (t *KDTree) FindNearest(lat, lng float64) *GeoName {
	if t == nil || t.root == nil {
		return nil
	}
	target := toCartesian(lat, lng)
	best, _ := findNearest(t.root, target, nil, math.MaxFloat64)
	return best
}

func findNearest(node *kdNode, target [3]float64, best *GeoName, bestDist float64) (*GeoName, float64) {
	if node == nil {
		return best, bestDist
	}

	dist := squaredDistance(node.place.Point3D, target)
	if dist < bestDist {
		best = node.place
		bestDist = dist
	}

	axis := node.axis
	diff := target[axis] - node.place.Point3D[axis]
	primary, secondary := node.left, node.right
	if diff >= 0 {
		primary, secondary = node.right, node.left
	}

	best, bestDist = findNearest(primary, target, best, bestDist)
	if diff*diff < bestDist {
		best, bestDist = findNearest(secondary, target, best, bestDist)
	}
	return best, bestDist
}

func squaredDistance(a, b [3]float64) float64 {
	dx := a[0] - b[0]
	dy := a[1] - b[1]
	dz := a[2] - b[2]
	return dx*dx + dy*dy + dz*dz
}
