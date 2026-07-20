package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"ReGeocodeCN/internal/model"
	"ReGeocodeCN/internal/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) http.Handler {
	h := &Handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("/localGeo/getGeo", h.handleGetGeo)
	return mux
}

func (h *Handler) handleGetGeo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	points, single, err := decodePoints(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, func() any {
		if single {
			return h.service.Reverse(points[0])
		}
		return h.service.ReverseBatch(points)
	}())
}

type flexibleFloat float64

func (f *flexibleFloat) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return errors.New("value cannot be empty")
	}
	if data[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		text = strings.TrimSpace(text)
		if text == "" {
			return errors.New("value cannot be empty")
		}
		value, err := parseFlexibleFloat(text)
		if err != nil {
			return err
		}
		*f = flexibleFloat(value)
		return nil
	}
	value, err := parseFlexibleFloat(string(data))
	if err != nil {
		return err
	}
	*f = flexibleFloat(value)
	return nil
}

type inputPoint struct {
	Lat flexibleFloat `json:"lat"`
	Lng flexibleFloat `json:"lng"`
}

func (p inputPoint) toModel() model.Point {
	return model.Point{Lat: float64(p.Lat), Lng: float64(p.Lng)}
}

func decodePoints(body io.Reader) ([]model.Point, bool, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, false, fmt.Errorf("read request body: %w", err)
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, false, errors.New("request body cannot be empty")
	}

	switch trimmed[0] {
	case '[':
		var points []inputPoint
		if err := json.Unmarshal(trimmed, &points); err != nil {
			return nil, false, fmt.Errorf("invalid points array: %w", err)
		}
		mapped, _, err := mapPoints(points)
		return mapped, false, err
	case '{':
		var wrapper struct {
			Points *[]inputPoint `json:"points"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err != nil {
			return nil, false, fmt.Errorf("invalid request body: %w", err)
		}
		if wrapper.Points != nil {
			points, _, err := mapPoints(*wrapper.Points)
			return points, false, err
		}
		var point inputPoint
		if err := json.Unmarshal(trimmed, &point); err != nil {
			return nil, false, fmt.Errorf("invalid point object: %w", err)
		}
		points, _, err := mapPoints([]inputPoint{point})
		return points, true, err
	default:
		return nil, false, errors.New("request body must be a point object, points wrapper, or point array")
	}
}

func mapPoints(points []inputPoint) ([]model.Point, bool, error) {
	if len(points) == 0 {
		return nil, false, errors.New("points cannot be empty")
	}
	result := make([]model.Point, 0, len(points))
	for _, point := range points {
		result = append(result, point.toModel())
	}
	return result, len(result) == 1, nil
}

func parseFlexibleFloat(text string) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", text)
	}
	return value, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
