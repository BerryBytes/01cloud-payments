package util

import (
	"fmt"
	"os"
)

type Config struct {
	DBDriver string `mapstructure:"DB_DRIVER"`
	DBSource string `mapstructure:"DB_SOURCE"`
}

func LoadConfig() (config Config, err error) {

	config.DBDriver = os.Getenv("DB_DRIVER")
	DBURL := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=disable password=%s", os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_NAME"), os.Getenv("DB_PASSWORD"))

	config.DBSource = DBURL
	return config, err
	// viper.AddConfigPath(path)
	// viper.SetConfigName("app")
	// viper.SetConfigType("env")

	// viper.AutomaticEnv()
	// err = viper.ReadInConfig()
	// if err != nil {
	// 	return
	// }
	// err = viper.Unmarshal(&config)
	// return
}
