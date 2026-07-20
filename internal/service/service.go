package service

import (
	"fmt"
	"strings"
	"unicode"

	"ReGeocodeCN/internal/config"
	"ReGeocodeCN/internal/coord"
	"ReGeocodeCN/internal/geodata"
	"ReGeocodeCN/internal/model"
)

type Service struct {
	level       string
	inputSystem coord.System
	dataSystem  coord.System
	dataset     *geodata.Dataset
	streetTree  *geodata.KDTree
}

func New(cfg *config.Config) (*Service, error) {
	inputSystem, err := coord.ParseSystem(cfg.JetGeo.Coordinate.InputSystem)
	if err != nil {
		return nil, err
	}
	dataSystem, err := coord.ParseSystem(cfg.JetGeo.Coordinate.DataSystem)
	if err != nil {
		return nil, err
	}
	level, err := parseLevel(cfg.JetGeo.Level)
	if err != nil {
		return nil, err
	}

	dataset, err := geodata.LoadDataset(cfg.JetGeo.GeoDataParentPath)
	if err != nil {
		return nil, err
	}
	places, err := geodata.LoadGeoNames(cfg.JetGeo.GeoDataCountryPath, true)
	if err != nil {
		return nil, err
	}

	return &Service{
		level:       level,
		inputSystem: inputSystem,
		dataSystem:  dataSystem,
		dataset:     dataset,
		streetTree:  geodata.NewKDTree(places),
	}, nil
}

func (s *Service) Reverse(point model.Point) *model.GeoInfo {
	queryPoint := coord.Convert(point, s.inputSystem, s.dataSystem)

	infoCh := make(chan *model.GeoInfo, 1)
	streetCh := make(chan string, 1)
	go func() {
		infoCh <- s.dataset.Lookup(queryPoint, s.level)
	}()
	go func() {
		streetCh <- s.lookupStreet(queryPoint)
	}()
	info := <-infoCh
	street := <-streetCh

	if info == nil {
		return nil
	}
	if street != "" {
		info.Street = street
		info.NormalizeFormatAddress()
	}
	return info
}

func (s *Service) ReverseBatch(points []model.Point) []*model.GeoInfo {
	results := make([]*model.GeoInfo, 0, len(points))
	for _, point := range points {
		results = append(results, s.Reverse(point))
	}
	return results
}

func (s *Service) lookupStreet(point model.Point) string {
	place := s.streetTree.FindNearest(point.Lat, point.Lng)
	if place == nil || place.AllNames == "" {
		return ""
	}
	parts := strings.Split(place.AllNames, ",")
	name := strings.TrimSpace(parts[len(parts)-1])
	if !isAllChinese(name) {
		return ""
	}
	return name
}

func isAllChinese(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

func parseLevel(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "district":
		return "district", nil
	case "province":
		return "province", nil
	case "city":
		return "city", nil
	default:
		return "", fmt.Errorf("unsupported level %q, expected province/city/district", value)
	}
}

func (s *Service) String() string {
	return fmt.Sprintf("Service(level=%s,input=%s,data=%s)", s.level, s.inputSystem, s.dataSystem)
}
