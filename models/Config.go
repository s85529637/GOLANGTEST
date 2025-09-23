package models

type DatabaseConfig struct {
	Host     string `json:"Host"`
	Port     int    `json:"Port"`
	User     string `json:"User"`
	Password string `json:"Password"`
	DBName   string `json:"DBName"`
}

type Config struct {
	AppName   string         `json:"AppName"`
	Port      int            `json:"Port"`
	DebugMode bool           `json:"DebugMode"`
	Database  DatabaseConfig `json:"Database"`
}
