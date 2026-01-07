package config

const (
	configPath = "./configs/.env"
)

type Configuration struct {
	Server ServerConfig
}

type ServerConfig struct {
	Address string
}
