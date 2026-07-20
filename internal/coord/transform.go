package coord

import (
	"fmt"
	"math"
	"strings"

	"ReGeocodeCN/internal/model"
)

type System string

const (
	WGS84 System = "wgs84"
	GCJ02 System = "gcj02"
	BD09  System = "bd09"
)

const (
	xPi = math.Pi * 3000.0 / 180.0
	a   = 6378245.0
	ee  = 0.00669342162296594323
)

func ParseSystem(value string) (System, error) {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(value), "-", ""), "_", ""))
	switch normalized {
	case "", "wgs84":
		return WGS84, nil
	case "gcj02":
		return GCJ02, nil
	case "bd09":
		return BD09, nil
	default:
		return "", fmt.Errorf("unsupported coordinate system %q, expected wgs84/gcj02/bd09", value)
	}
}

func Convert(point model.Point, source, target System) model.Point {
	if source == target {
		return point
	}
	switch {
	case source == WGS84 && target == GCJ02:
		return wgs84ToGcj02(point)
	case source == WGS84 && target == BD09:
		return gcj02ToBd09(wgs84ToGcj02(point))
	case source == GCJ02 && target == WGS84:
		return gcj02ToWgs84(point)
	case source == GCJ02 && target == BD09:
		return gcj02ToBd09(point)
	case source == BD09 && target == GCJ02:
		return bd09ToGcj02(point)
	case source == BD09 && target == WGS84:
		return gcj02ToWgs84(bd09ToGcj02(point))
	default:
		return point
	}
}

func wgs84ToGcj02(point model.Point) model.Point {
	lat, lng := point.Lat, point.Lng
	if outOfChina(lat, lng) {
		return point
	}
	dLat := transformLat(lng-105.0, lat-35.0)
	dLng := transformLng(lng-105.0, lat-35.0)
	radLat := lat / 180.0 * math.Pi
	magic := math.Sin(radLat)
	magic = 1 - ee*magic*magic
	sqrtMagic := math.Sqrt(magic)
	dLat = (dLat * 180.0) / ((a * (1 - ee)) / (magic * sqrtMagic) * math.Pi)
	dLng = (dLng * 180.0) / (a / sqrtMagic * math.Cos(radLat) * math.Pi)
	return model.Point{Lat: lat + dLat, Lng: lng + dLng}
}

func gcj02ToWgs84(point model.Point) model.Point {
	lat, lng := point.Lat, point.Lng
	if outOfChina(lat, lng) {
		return point
	}
	gcjPoint := wgs84ToGcj02(point)
	return model.Point{Lat: lat*2 - gcjPoint.Lat, Lng: lng*2 - gcjPoint.Lng}
}

func gcj02ToBd09(point model.Point) model.Point {
	lat, lng := point.Lat, point.Lng
	z := math.Sqrt(lng*lng+lat*lat) + 0.00002*math.Sin(lat*xPi)
	theta := math.Atan2(lat, lng) + 0.000003*math.Cos(lng*xPi)
	return model.Point{Lat: z*math.Sin(theta) + 0.006, Lng: z*math.Cos(theta) + 0.0065}
}

func bd09ToGcj02(point model.Point) model.Point {
	x := point.Lng - 0.0065
	y := point.Lat - 0.006
	z := math.Sqrt(x*x+y*y) - 0.00002*math.Sin(y*xPi)
	theta := math.Atan2(y, x) - 0.000003*math.Cos(x*xPi)
	return model.Point{Lat: z * math.Sin(theta), Lng: z * math.Cos(theta)}
}

func outOfChina(lat, lng float64) bool {
	return lng < 72.004 || lng > 137.8347 || lat < 0.8293 || lat > 55.8271
}

func transformLat(x, y float64) float64 {
	ret := -100.0 + 2.0*x + 3.0*y + 0.2*y*y + 0.1*x*y + 0.2*math.Sqrt(math.Abs(x))
	ret += (20.0*math.Sin(6.0*x*math.Pi) + 20.0*math.Sin(2.0*x*math.Pi)) * 2.0 / 3.0
	ret += (20.0*math.Sin(y*math.Pi) + 40.0*math.Sin(y/3.0*math.Pi)) * 2.0 / 3.0
	ret += (160.0*math.Sin(y/12.0*math.Pi) + 320*math.Sin(y*math.Pi/30.0)) * 2.0 / 3.0
	return ret
}

func transformLng(x, y float64) float64 {
	ret := 300.0 + x + 2.0*y + 0.1*x*x + 0.1*x*y + 0.1*math.Sqrt(math.Abs(x))
	ret += (20.0*math.Sin(6.0*x*math.Pi) + 20.0*math.Sin(2.0*x*math.Pi)) * 2.0 / 3.0
	ret += (20.0*math.Sin(x*math.Pi) + 40.0*math.Sin(x/3.0*math.Pi)) * 2.0 / 3.0
	ret += (150.0*math.Sin(x/12.0*math.Pi) + 300.0*math.Sin(x/30.0*math.Pi)) * 2.0 / 3.0
	return ret
}
