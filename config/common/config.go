package common

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Host string `mapstructure:"host"`
	} `mapstructure:"server"`
	SQL struct {
		Local DBConfig `mapstructure:"local"`
		Dev   DBConfig `mapstructure:"dev"`
	} `mapstructure:"sql"`
	Mode string `mapstructure:"mode"`
}
type DBConfig struct {
	Datasource struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"datasource"`
}
