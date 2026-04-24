package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Conf struct {
	Milvus struct {
		Addr string `yaml:"addr"`
		Dim  int    `yaml:"dim"`
	} `yaml:"milvus"`
	PrometheusUrl struct {
		DcosAddr string `yaml:"dcosAddr"`
	} `yaml:"prometheusUrl"`
}

func Init() *Conf {
	c := &Conf{}
	file, err := os.ReadFile("config/config.yaml")
	if err != nil {
		fmt.Println("read config.yaml err:", err)
		panic(err)
	}
	if err = yaml.Unmarshal(file, c); err != nil {
		fmt.Println("unmarshal config.yaml err:", err)
		panic(err)
	}
	return c
}
