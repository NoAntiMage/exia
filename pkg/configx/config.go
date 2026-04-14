package configx

import (
	"log"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v2"
)

var CONFIG GlobalConfig

type GlobalConfig struct {
	Database DatabaseConfig `yaml:"database"`
	Cache    CacheConfig    `yaml:"cache"`
	Mode     string         `yaml:"mode"`
}

var once sync.Once

func GetConfig() GlobalConfig {
	return CONFIG
}

func Init() {
	once.Do(func() {
		workdir, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		configPath := filepath.Join(workdir, "config", "config.yaml")
		// configPath := filepath.Join(workdir, "config", "dev.yaml")
		file, err := os.Open(configPath)
		if err != nil {
			log.Println(err)
			panic(err)
		}
		defer file.Close()

		err = yaml.NewDecoder(file).Decode(&CONFIG)
		if err != nil {
			log.Println(err)
			panic(err)
		}
		log.Printf("appConfig fetch : %+v\n", CONFIG)
	})
}

func NewConfig() (config GlobalConfig) {
	return config
}
