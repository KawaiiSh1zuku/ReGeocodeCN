package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	JetGeo JetGeoConfig `yaml:"jetgeo"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type JetGeoConfig struct {
	Level              string           `yaml:"level"`
	GeoDataParentPath  string           `yaml:"geo-data-parent-path"`
	GeoDataCountryPath string           `yaml:"geo-data-country-path"`
	Coordinate         CoordinateConfig `yaml:"coordinate"`
}

type CoordinateConfig struct {
	InputSystem string `yaml:"input-system"`
	DataSystem  string `yaml:"data-system"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Port == 0 {
		c.Server.Port = 5555
	}
	if c.JetGeo.Level == "" {
		c.JetGeo.Level = "district"
	}
	if c.JetGeo.Coordinate.InputSystem == "" {
		c.JetGeo.Coordinate.InputSystem = "wgs84"
	}
	if c.JetGeo.Coordinate.DataSystem == "" {
		c.JetGeo.Coordinate.DataSystem = "wgs84"
	}
}

func (c *Config) validate() error {
	if c.JetGeo.GeoDataParentPath == "" {
		return errors.New("jetgeo.geo-data-parent-path is required")
	}
	if c.JetGeo.GeoDataCountryPath == "" {
		return errors.New("jetgeo.geo-data-country-path is required")
	}
	return nil
}

func (c *Config) ServerAddress() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}
