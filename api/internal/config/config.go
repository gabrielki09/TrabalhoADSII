package config

import (
	envhelper "oriental-systems/internal/helpers/env"
	"strings"
)

type ApiConfig struct {
	Port string
}

type DatabaseConfig struct {
	DbHost     *string
	DbPort     *string
	DbDatabase *string
	DbUserName *string
	DbPassword *string

	DatabaseURL *string
}

type Config struct {
	DatabaseConfig *DatabaseConfig
	ApiConfig      *ApiConfig
}

func loadApiConfig() (*ApiConfig, error) {
	port, err := envhelper.GetEnvValue("PORT")
	if err != nil {
		return nil, err
	}

	return &ApiConfig{
		Port: port,
	}, nil
}

func LoadDbConfig() (*DatabaseConfig, error) {
	appEnvMode, err := envhelper.GetEnvValue("APP_ENV")
	if err != nil {
		return nil, err
	}

	if appEnvMode == "prod" {
		dbURL, err := envhelper.GetEnvValue("DATABASE_URL")
		if err != nil {
			return nil, err
		}

		return &DatabaseConfig{
			DatabaseURL: &dbURL,
		}, nil
	}

	if strings.ToLower(strings.TrimSpace(appEnvMode)) == "dev" {
		dbHost, err := envhelper.GetEnvValue("DB_HOST")
		if err != nil {
			return nil, err
		}

		dbPort, err := envhelper.GetEnvValue("DB_PORT")
		if err != nil {
			return nil, err
		}

		dbName, err := envhelper.GetEnvValue("DB_DATABASE")
		if err != nil {
			return nil, err
		}

		dbUser, err := envhelper.GetEnvValue("DB_USERNAME")
		if err != nil {
			return nil, err
		}

		dbPassword, err := envhelper.GetEnvValue("DB_PASSWORD")
		if err != nil {
			return nil, err
		}

		return &DatabaseConfig{
			DbHost:     &dbHost,
			DbPort:     &dbPort,
			DbDatabase: &dbName,
			DbUserName: &dbUser,
			DbPassword: &dbPassword,
		}, nil
	}

	return nil, nil
}

func LoadConfig() (*Config, error) {
	dbConfig, err := LoadDbConfig()
	if err != nil {
		return nil, err
	}

	apiConfig, err := loadApiConfig()
	if err != nil {
		return nil, err
	}

	return &Config{
		ApiConfig:      apiConfig,
		DatabaseConfig: dbConfig,
	}, nil
}
