package config

import (
	"fmt"
	"gotest/models"
	"log"

	"github.com/spf13/viper"
)

var CurrentPartner *models.Partner

func LoadConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	fmt.Println("Config file used:", viper.ConfigFileUsed())

	// 解析 struct
	var cfg struct {
		Partners struct {
			Public  string `yaml:"public"`
			Private string `yaml:"private"`
		} `yaml:"partners"`
	}

	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Unable to decode into struct: %v", err)
	}

	CurrentPartner = &models.Partner{
		Public:  cfg.Partners.Public,
		Private: cfg.Partners.Private,
	}
	
}
