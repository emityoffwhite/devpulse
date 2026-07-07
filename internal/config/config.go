package config

type Theme struct {
	Compact bool `yaml:"compact"`
}

type Config struct {
	RefreshRate int      `yaml:"refresh_rate"`
	Widgets     []string `yaml:"widgets"`
	Theme       Theme    `yaml:"theme"`
}
