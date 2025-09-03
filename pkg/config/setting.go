package config

import "cloud/pkg/utils"

type Setting struct {
	Servers []utils.ServerConfig `yaml:"server"`
}
