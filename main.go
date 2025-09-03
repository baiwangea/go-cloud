package main

import (
	"cloud/pkg/config"
	"cloud/pkg/utils"
	"cloud/service"
	"gopkg.in/yaml.v3"
	"io/ioutil"
)

var setting config.Setting

func main() {
	yamlFile, err := ioutil.ReadFile("./config/setting.yaml")
	utils.HandleErr(err)

	err = yaml.Unmarshal(yamlFile, &setting)
	utils.HandleErr(err)

	service.DealSsh(&setting)
}
