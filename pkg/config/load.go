package config

import (
	"fmt"

	"github.com/spf13/viper"
)

func LoadConfig() (*Config, error) {

	viper.SetDefault("mongoConfig.maxPoolSize", 100)
	viper.SetDefault("mongoConfig.minPoolSize", 10)
	viper.SetDefault("mongoConfig.maxConnecting", 20)

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}
	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, err
	}

	err = validateConfig(&config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func validateConfig(config *Config) error {
	if err := validateMongoConfig(&config.MongoConfig); err != nil {
		return err
	}
	return nil
}

func validateMongoConfig(mongoConfig *MongoConfig) error {
	if mongoConfig.MongoURI == "" {
		return fmt.Errorf("mongoURI is required")
	}
	if mongoConfig.Username == "" {
		return fmt.Errorf("username is required")
	}
	if mongoConfig.Password == "" {
		return fmt.Errorf("password is required")
	}
	if mongoConfig.MaxPoolSize == 0 {
		return fmt.Errorf("maxPoolSize is required")
	}
	if mongoConfig.MinPoolSize == 0 {
		return fmt.Errorf("minPoolSize is required")
	}
	if mongoConfig.MaxConnecting == 0 {
		return fmt.Errorf("maxConnecting is required")
	}
	return nil
}
