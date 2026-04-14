package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Title    string             `yaml:"title"`
	Subtitle string             `yaml:"subtitle"`
	Theme    yaml.Node          `yaml:"theme"`
	Font     string             `yaml:"font"`
	Apps     []App              `yaml:"apps"`
	Bookmarks []BookmarkCategory `yaml:"bookmarks"`

	// Resolved values (not from YAML)
	ThemeColors ThemeColors `yaml:"-"`
	FontFamily  string     `yaml:"-"`
}

type ThemeColors struct {
	Background string
	Primary    string
	Accent     string
}

type App struct {
	Name        string `yaml:"name"`
	URL         string `yaml:"url"`
	Icon        string `yaml:"icon"`
	Description string `yaml:"description"`
}

type BookmarkCategory struct {
	Category string         `yaml:"category"`
	Links    []BookmarkLink `yaml:"links"`
}

type BookmarkLink struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

var themePresets = map[string]ThemeColors{
	"tron":       {Background: "#242B33", Primary: "#EFFBFF", Accent: "#6EE2FF"},
	"blackboard": {Background: "#1a1a2e", Primary: "#FFFDE7", Accent: "#e0e0e0"},
	"espresso":   {Background: "#1b1b1a", Primary: "#D1B59A", Accent: "#8B6F4E"},
	"blues":      {Background: "#2B2C56", Primary: "#EFF1FC", Accent: "#6677EB"},
	"chalk":      {Background: "#263238", Primary: "#AABBC3", Accent: "#FF869A"},
	"lime":       {Background: "#263238", Primary: "#C5E1A5", Accent: "#AEEA00"},
	"paper":      {Background: "#F8F6F1", Primary: "#4C432E", Accent: "#B8860B"},
	"gazette":    {Background: "#F2F7FF", Primary: "#1a1a1a", Accent: "#4A90D9"},
	"vibe":       {Background: "#f8fafc", Primary: "#0f172a", Accent: "#64748b"},
}

var fontStacks = map[string]string{
	"sans-serif": `-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif`,
	"serif":      `Charter, "Bitstream Charter", "Sitka Text", Cambria, serif`,
	"mono":       `"SF Mono", "Cascadia Mono", "Segoe UI Mono", "DejaVu Sans Mono", Consolas, monospace`,
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := resolveTheme(&cfg); err != nil {
		return nil, fmt.Errorf("resolving theme: %w", err)
	}
	resolveFont(&cfg)
	applyDefaults(&cfg)

	return &cfg, nil
}

func resolveTheme(cfg *Config) error {
	// Default to tron if theme not specified
	if cfg.Theme.Kind == 0 {
		cfg.ThemeColors = themePresets["tron"]
		return nil
	}

	// If theme is a scalar (string), look up preset
	if cfg.Theme.Kind == yaml.ScalarNode {
		name := cfg.Theme.Value
		preset, ok := themePresets[name]
		if !ok {
			return fmt.Errorf("unknown theme preset: %q", name)
		}
		cfg.ThemeColors = preset
		return nil
	}

	// If theme is a mapping, parse custom colors
	if cfg.Theme.Kind == yaml.MappingNode {
		var custom ThemeColors
		if err := cfg.Theme.Decode(&custom); err != nil {
			return fmt.Errorf("decoding custom theme: %w", err)
		}
		if custom.Background == "" || custom.Primary == "" || custom.Accent == "" {
			return fmt.Errorf("custom theme must specify background, primary, and accent")
		}
		cfg.ThemeColors = custom
		return nil
	}

	return fmt.Errorf("theme must be a preset name or a mapping with background/primary/accent")
}

func resolveFont(cfg *Config) {
	if cfg.Font == "" {
		cfg.Font = "sans-serif"
	}
	stack, ok := fontStacks[cfg.Font]
	if !ok {
		cfg.FontFamily = fontStacks["sans-serif"]
		return
	}
	cfg.FontFamily = stack
}

func applyDefaults(cfg *Config) {
	if cfg.Title == "" {
		cfg.Title = "torch"
	}
}
