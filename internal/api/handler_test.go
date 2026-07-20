package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"ReGeocodeCN/internal/config"
	"ReGeocodeCN/internal/service"
)

func TestHandleGetGeoSingleAndBatch(t *testing.T) {
	cfg := &config.Config{}
	cfg.Server.Port = 5555
	cfg.JetGeo.Level = "district"
	cfg.JetGeo.GeoDataParentPath = filepath.Join("..", "..", "testdata", "geodata")
	cfg.JetGeo.GeoDataCountryPath = filepath.Join("..", "..", "testdata", "CN.txt")
	cfg.JetGeo.Coordinate.InputSystem = "wgs84"
	cfg.JetGeo.Coordinate.DataSystem = "wgs84"

	svc, err := service.New(cfg)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	handler := NewHandler(svc)

	t.Run("single", func(t *testing.T) {
		body := []byte(`{"lng":"5","lat":"5"}`)
		req := httptest.NewRequest(http.MethodPost, "/localGeo/getGeo", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
		}

		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if got["province"] != "测试省" {
			t.Fatalf("province mismatch: %#v", got["province"])
		}
		if got["city"] != "测试市" {
			t.Fatalf("city mismatch: %#v", got["city"])
		}
		if got["district"] != "测试区" {
			t.Fatalf("district mismatch: %#v", got["district"])
		}
		if got["street"] != "测试街道" {
			t.Fatalf("street mismatch: %#v", got["street"])
		}
	})

	t.Run("batch wrapper", func(t *testing.T) {
		body := []byte(`{"points":[{"lng":5,"lat":5},{"lng":50,"lat":50}]}`)
		req := httptest.NewRequest(http.MethodPost, "/localGeo/getGeo", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
		}

		var got []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("response length mismatch: %d", len(got))
		}
		if got[0]["adcode"] != "110101" {
			t.Fatalf("first adcode mismatch: %#v", got[0]["adcode"])
		}
		if got[1] != nil {
			t.Fatalf("second item should be null, got %#v", got[1])
		}
	})
}
