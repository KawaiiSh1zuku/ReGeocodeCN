package geodata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"ReGeocodeCN/internal/model"
)

type Dataset struct {
	root string

	provinces []*Region

	cityFiles     map[string][]string
	districtFiles map[string][]string

	mu            sync.RWMutex
	cityCache     map[string][]*Region
	districtCache map[string][]*Region
}

func LoadDataset(root string) (*Dataset, error) {
	d := &Dataset{
		root:          root,
		cityFiles:     make(map[string][]string),
		districtFiles: make(map[string][]string),
		cityCache:     make(map[string][]*Region),
		districtCache: make(map[string][]*Region),
	}
	if err := d.loadProvinces(); err != nil {
		return nil, err
	}
	if err := d.indexLevel("city", d.cityFiles); err != nil {
		return nil, err
	}
	if err := d.indexLevel("district", d.districtFiles); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *Dataset) Lookup(point model.Point, level string) *model.GeoInfo {
	info := &model.GeoInfo{Level: "province"}
	province := findRegion(d.provinces, point)
	if province == nil {
		return nil
	}
	info.SetRegion(province.Level, province.Name, province.Code)
	info.Adcode = province.Code
	info.Level = province.Level

	if allowsLevel(level, "city") {
		cities, err := d.loadChildren("city", province.Code)
		if err == nil {
			if city := findRegion(cities, point); city != nil {
				info.SetRegion(city.Level, city.Name, city.Code)
				info.Adcode = city.Code
				info.Level = city.Level
			}
		}
	}

	if allowsLevel(level, "district") && info.Adcode != "" {
		districts, err := d.loadChildren("district", info.Adcode)
		if err == nil {
			if district := findRegion(districts, point); district != nil {
				info.SetRegion(district.Level, district.Name, district.Code)
				info.Adcode = district.Code
				info.Level = district.Level
			}
		}
	}

	info.NormalizeFormatAddress()
	return info
}

func allowsLevel(configLevel, queryLevel string) bool {
	order := map[string]int{
		"province": 0,
		"city":     1,
		"district": 2,
	}
	return order[strings.ToLower(configLevel)] >= order[queryLevel]
}

func (d *Dataset) loadProvinces() error {
	paths, err := filepath.Glob(filepath.Join(d.root, "province", "*.json"))
	if err != nil {
		return fmt.Errorf("glob province files: %w", err)
	}
	regions, err := loadRegions(paths)
	if err != nil {
		return err
	}
	sortRegions(regions)
	d.provinces = regions
	return nil
}

func (d *Dataset) indexLevel(level string, dst map[string][]string) error {
	paths, err := filepath.Glob(filepath.Join(d.root, level, "*.json"))
	if err != nil {
		return fmt.Errorf("glob %s files: %w", level, err)
	}
	for _, path := range paths {
		meta, err := parseRegionFileName(filepath.Base(path))
		if err != nil {
			return err
		}
		dst[meta.ParentCode] = append(dst[meta.ParentCode], path)
	}
	for _, files := range dst {
		sort.Strings(files)
	}
	return nil
}

func (d *Dataset) loadChildren(level, parentCode string) ([]*Region, error) {
	cache, files := d.cacheFor(level)

	d.mu.RLock()
	if regions, ok := cache[parentCode]; ok {
		d.mu.RUnlock()
		return regions, nil
	}
	paths := append([]string(nil), files[parentCode]...)
	d.mu.RUnlock()

	if len(paths) == 0 {
		return nil, nil
	}
	regions, err := loadRegions(paths)
	if err != nil {
		return nil, err
	}
	sortRegions(regions)

	d.mu.Lock()
	cache[parentCode] = regions
	d.mu.Unlock()
	return regions, nil
}

func (d *Dataset) cacheFor(level string) (map[string][]*Region, map[string][]string) {
	switch level {
	case "city":
		return d.cityCache, d.cityFiles
	case "district":
		return d.districtCache, d.districtFiles
	default:
		return nil, nil
	}
}

func findRegion(regions []*Region, point model.Point) *Region {
	for _, region := range regions {
		if region.Contains(point) {
			return region
		}
	}
	return nil
}

func loadRegions(paths []string) ([]*Region, error) {
	regions := make([]*Region, 0, len(paths))
	for _, path := range paths {
		region, err := loadRegion(path)
		if err != nil {
			return nil, err
		}
		regions = append(regions, region)
	}
	return regions, nil
}

func loadRegion(path string) (*Region, error) {
	meta, err := parseRegionFileName(filepath.Base(path))
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read region file %q: %w", path, err)
	}

	var raw [][]model.Point
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse region file %q: %w", path, err)
	}

	region := &Region{
		Level:      meta.Level,
		ParentCode: meta.ParentCode,
		Code:       meta.Code,
		Name:       meta.Name,
		Bounds:     NewBounds(),
	}
	for _, points := range raw {
		if len(points) == 0 {
			continue
		}
		polygon := Polygon{
			Points: points,
			Bounds: NewBounds(),
		}
		for _, point := range points {
			polygon.Bounds.Extend(point)
			region.Bounds.Extend(point)
		}
		region.Polygons = append(region.Polygons, polygon)
	}
	return region, nil
}

type regionMeta struct {
	Level      string
	ParentCode string
	Code       string
	Name       string
}

func parseRegionFileName(fileName string) (regionMeta, error) {
	trimmed := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	parts := strings.Split(trimmed, "_")
	if len(parts) < 3 {
		return regionMeta{}, fmt.Errorf("invalid region filename %q", fileName)
	}
	level := parts[0]
	switch level {
	case "province":
		return regionMeta{
			Level: level,
			Code:  parts[1],
			Name:  strings.Join(parts[2:], "_"),
		}, nil
	case "city", "district":
		if len(parts) < 4 {
			return regionMeta{}, fmt.Errorf("invalid region filename %q", fileName)
		}
		return regionMeta{
			Level:      level,
			ParentCode: parts[1],
			Code:       parts[2],
			Name:       strings.Join(parts[3:], "_"),
		}, nil
	default:
		return regionMeta{}, fmt.Errorf("unknown region level in filename %q", fileName)
	}
}

func sortRegions(regions []*Region) {
	sort.Slice(regions, func(i, j int) bool {
		return regions[i].Code < regions[j].Code
	})
}
