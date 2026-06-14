package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	MetaHost          string `json:"meta_host"`
	MetaPort          int    `json:"meta_port"`
	TokenSecret       string `json:"token_secret"`
	TokenAlgorithm    string `json:"token_algorithm"`
	RqliteConsistency string `json:"rqlite_consistency"` // strong, weak, none
	RqliteUsername    string `json:"rqlite_username"`    // 可选
	RqlitePassword    string `json:"rqlite_password"`    // 可选
}

var GlobalConfig *Config

func LoadConfig(infile string) error {
	file, err := os.ReadFile(infile)
	if err != nil {
		return err
	}

	GlobalConfig = &Config{}
	if err := json.Unmarshal(file, GlobalConfig); err != nil {
		return err
	}
	
	// 设置默认一致性级别
	if GlobalConfig.RqliteConsistency == "" {
		GlobalConfig.RqliteConsistency = "strong"
	}
	
	return nil
}

func GetConfig() *Config {
	return GlobalConfig
}