package config

type Config struct {
	MongoConfig MongoConfig `yaml:"mongoConfig" mapstructure:"mongoConfig"`
}

type MongoConfig struct {
	MongoURI string `yaml:"mongoURI" mapstructure:"mongoURI"`
	Database string `yaml:"database" mapstructure:"database"`

	Username   string `yaml:"username" mapstructure:"username"`
	Password   string `yaml:"password" mapstructure:"password"`
	AuthSource string `yaml:"authSource" mapstructure:"authSource"`

	MaxPoolSize uint64 `yaml:"maxPoolSize" mapstructure:"maxPoolSize"`
	MinPoolSize uint64 `yaml:"minPoolSize" mapstructure:"minPoolSize"`

	MaxConnIdleTime uint64 `yaml:"maxConnIdleTime" mapstructure:"maxConnIdleTime"`
	MaxConnecting   uint64 `yaml:"maxConnecting" mapstructure:"maxConnecting"`
}
