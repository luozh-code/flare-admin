package common

type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Host string `mapstructure:"host"`
	} `mapstructure:"server"`
	SQL struct {
		Datasource struct {
			URL string `mapstructure:"url"`
		} `mapstructure:"datasource"`
	} `mapstructure:"sql"`
}
