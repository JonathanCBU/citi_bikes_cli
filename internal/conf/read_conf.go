package conf

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

var dummyConfig = `
# Card Collections
favorites = ["MacDougal St & Prince St", "W Broadway & Spring St", "6 Ave & Broome St"]
`

const confPath string = ".config/bcli/bcli.toml"

type Config struct {
	Favorites []string
}

func parseConfig(conf string) (*Config, error) {
	var confObj Config
	_, err := toml.Decode(conf, &confObj)
	if err != nil {
		return nil, err
	}
	return &confObj, nil
}

func GetConfig() *Config {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	p := filepath.Join(home, confPath)
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}

	conf, err := parseConfig(string(data))
	if err != nil {
		return nil
	}
	return conf
}
