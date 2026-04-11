package global

type Configuration struct {
	ServerConfig ServerConfig
	DBData       DBData
	RedisConfig  RedisConfig
}

type ServerConfig struct {
	Port               string
	RpcServerPort      string
	RpcWecomHost       string
	RpcBookingHost     string
	RpcTrackHost       string
	Tls                bool
	CertFile           string
	KeyFile            string
	CaFile             string
	ServerNameOverride string
}

type DBData struct {
	DBType         string
	User           string
	Password       string
	Host           string
	DBName         string
	DBPort         string
	DbLogMode      bool
	DbMaxIdleConns int
	DbMaxOpenConns int
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}
