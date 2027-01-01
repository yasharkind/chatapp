package appconfig

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
		Mode string `yaml:"mode"`
		TLS  bool   `yaml:"tls"`
		Prod bool   `yaml:"prod"`
		MessageLimit int `yaml:"message_limit"`
	} `yaml:"server"`

	DataBase struct {
		MySql struct {
			Url	   	     string `yaml:"url"`
			MaxIdleConns int    `yaml:"max_idle_conns"`
			MaxOpenConns int    `yaml:"max_open_conns"`
		} `yaml:"mysql"`
	} `yaml:"database"`
	Secret string `yaml:"secret"`
	S3 struct {
		Region    string `yaml:"region"`
		Bucket    string `yaml:"bucket"`
		AccessKey string `yaml:"access_key"`
		SecretKey string `yaml:"secret_key"`
		Endpoint  string `yaml:"endpoint"`
	} `yaml:"s3"`
}

func NewConfig(configPath string) (*Config, error) {
	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	config := new(Config)

	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}
	return config, nil
}
