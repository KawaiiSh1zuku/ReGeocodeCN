package coord

import (
	"math"
	"testing"

	"ReGeocodeCN/internal/model"
)

func TestConvertRoundTripGCJ02(t *testing.T) {
	source := model.Point{Lat: 39.908823, Lng: 116.39747}
	gcj := Convert(source, WGS84, GCJ02)
	restored := Convert(gcj, GCJ02, WGS84)

	if math.Abs(source.Lat-restored.Lat) > 0.01 {
		t.Fatalf("latitude round trip too large: got %f want near %f", restored.Lat, source.Lat)
	}
	if math.Abs(source.Lng-restored.Lng) > 0.01 {
		t.Fatalf("longitude round trip too large: got %f want near %f", restored.Lng, source.Lng)
	}
}
