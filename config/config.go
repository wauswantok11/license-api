package config

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"

	"license-api/pkg/util"
)

type Config struct {
	App    appConfig
	Secret secretCfg
	Server serverCfg 
	DBMain mariadbCfg  
	DBLog  mariadbCfg
	Mongo  MongodbCfg
	Redis  redisCfg
}

type appConfig struct {
	Name       string
	Version    string
	Mode       string
	PrefixPath string
	StorageDir string
	LogLevel   logrus.Level
}

type secretCfg struct {
	EncryptKey string
}

func (c *appConfig) IsDebug() bool {
	return c.LogLevel == logrus.DebugLevel
}

func LoadConfig(file string, version string) *Config {
	viper.SetConfigFile(file)
	err := viper.ReadInConfig()
	if err != nil {
		logrus.Fatalln("load config file error:", err.Error())
	}

	// Set default configuration
	// Main app
	viper.SetDefault("app.name", "HealthID")
	viper.SetDefault("app.version", version)
	viper.SetDefault("app.mode", EnvDevelopment)
	viper.SetDefault("app.storage", "./storage")
	viper.SetDefault("app.prefix.path", "/api")
	viper.SetDefault("app.log.level", "debug")

	// Secret
	viper.SetDefault("secret.encrypt.key", "")

	// Server
	viper.SetDefault("server.listen", ServerListen)
	viper.SetDefault("server.port", ServerPort)
	viper.SetDefault("server.timeout.read", ServerTimeoutRead)
	viper.SetDefault("server.timeout.write", ServerTimeoutWrite)
	viper.SetDefault("server.timeout.idle", ServerTimeoutIdle)
	viper.SetDefault("server.header", viper.GetString("app.name"))
	viper.SetDefault("server.proxy.header", fiber.HeaderXForwardedFor)
	viper.SetDefault("server.enable.cors", "false")

	// Syslog
	viper.SetDefault("syslog.enable", "false")
	viper.SetDefault("syslog.server", "127.0.0.1")
	viper.SetDefault("syslog.port", "514")
	viper.SetDefault("syslog.protocol", "udp")

	// DBMain
	viper.SetDefault("db.main.host", MariadbHost)
	viper.SetDefault("db.main.port", MariadbPort)
	viper.SetDefault("db.main.username", "")
	viper.SetDefault("db.main.password", "")
	viper.SetDefault("db.main.database", "")

	// DBLog
	viper.SetDefault("db.log.host", MariadbHost)
	viper.SetDefault("db.log.port", MariadbPort)
	viper.SetDefault("db.log.username", "")
	viper.SetDefault("db.log.password", "")
	viper.SetDefault("db.log.database", "")

	// Mongo
	viper.SetDefault("mongo.connection", "")

	// Redis
	viper.SetDefault("redis.host", RedisHost)
	viper.SetDefault("redis.port", RedisPort)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.database", RedisDb)

	// Set configuration
	config := &Config{
		App: appConfig{
			Name:       viper.GetString("app.name"),
			Version:    viper.GetString("app.version"),
			Mode:       viper.GetString("app.mode"),
			PrefixPath: viper.GetString("app.prefix.path"),
			StorageDir: viper.GetString("app.storage"),
		},
		Secret: secretCfg{
			EncryptKey: viper.GetString("secret.encrypt.key"),
		},
		Server: serverCfg{
			ListenIp:     viper.GetString("server.listen"),
			Port:         viper.GetString("server.port"),
			TimeoutRead:  util.ParseDuration(viper.GetString("server.timeout.read")),
			TimeoutWrite: util.ParseDuration(viper.GetString("server.timeout.write")),
			TimeoutIdle:  util.ParseDuration(viper.GetString("server.timeout.idle")),
			ServerHeader: viper.GetString("server.header"),
			ProxyHeader:  viper.GetString("server.proxy.header"),
			EnableCORS:   viper.GetBool("server.enable.cors"),
		},
		// Syslog: syslogCfg{
		// 	Enable:   viper.GetString("syslog.enable") == "true",
		// 	Server:   viper.GetString("syslog.server"),
		// 	Port:     viper.GetString("syslog.port"),
		// 	Protocol: viper.GetString("syslog.protocol"),
		// },
		// Tracer: tracerCfg{
		// 	Enable: viper.GetString("tracer.enable") == "true",
		// 	Url:    viper.GetString("tracer.url"),
		// },
		DBMain: mariadbCfg{
			Host:     viper.GetString("db.main.host"),
			Port:     viper.GetString("db.main.port"),
			User:     viper.GetString("db.main.username"),
			Password: viper.GetString("db.main.password"),
			Database: viper.GetString("db.main.database"),
		},
		DBLog: mariadbCfg{
			Host:     viper.GetString("db.log.host"),
			Port:     viper.GetString("db.log.port"),
			User:     viper.GetString("db.log.username"),
			Password: viper.GetString("db.log.password"),
			Database: viper.GetString("db.log.database"),
		},
		Mongo: MongodbCfg{
			Connection: viper.GetString("mongo.connection"),
		},
		Redis: redisCfg{
			Host:     viper.GetString("redis.host"),
			Port:     viper.GetString("redis.port"),
			Password: viper.GetString("redis.password"),
			Database: viper.GetString("redis.database"),
		},
		// DHP: dhpCfg{
		// 	Url:           viper.GetString("dhp.url"),
		// 	ServiceId:     viper.GetString("dhp.service.id"),
		// 	ServiceSecret: viper.GetString("dhp.service.secret"),
		// },
		// MophLine: mophLineCfg{
		// 	Url: viper.GetString("moph_line.url"),
		// },
		// MophAccountCenter: mophAccountCenterCfg{
		// 	Url:          viper.GetString("moph_account_center.url"),
		// 	Username:     viper.GetString("moph_account_center.username"),
		// 	HashPassword: viper.GetString("moph_account_center.hash_password"),
		// 	HCode:        viper.GetString("moph_account_center.hcode"),
		// },
	}

	config.App.LogLevel, err = logrus.ParseLevel(viper.GetString("app.log.level"))
	if err != nil {
		config.App.LogLevel = logrus.InfoLevel
	}
	return config
}
