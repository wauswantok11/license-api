package app

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	// connect	"license-api/config"
	"license-api/pkg/database"
	"license-api/pkg/mongodb"
)

func (ctx *Context) NewMongoClient() (*mongodb.Client, error) {
	logrus.Infoln("[*] Initialize mongodb datastore")
	cfg := mongodb.Config{
		Connection: &ctx.Config.Mongo.Connection,
	}
	c := mongodb.NewWithConfig(cfg)
	if err := c.Connect(); err != nil {
		logrus.Errorln("[*] mongo connection error:", err.Error())
		return nil, err
	}
	return &c, nil
}

func (ctx *Context) NewMariaDBClient(identifier string, h string, p string, user string, pass string, name string, debug bool, ) (*database.Client, error) {
	logrus.Infoln("[*] Initialize database", identifier)
	db := database.NewWithConfig(
		database.Config{
			Host:      h,
			Port:      p,
			Username:  user,
			Password:  pass,
			Name:      name,
			DebugMode: debug,
		},
	)
	logrus.Infoln("[*] Connecting to database", identifier, "...")
	if err := db.ConnectWithGormConfig(gorm.Config{}); err != nil {
		logrus.Errorln("[x] database", identifier, "connection error:", err.Error())
		return nil, err
	}
	logrus.Infoln("[*] Connected to database", identifier, ctx.Config.DBMain.Host, "name", ctx.Config.DBMain.Database)
	// if ctx.Tracer != nil {
	// 	_ = db.Ctx().Use(otelgorm.NewPlugin())
	// }
	return &db, nil
}

func (ctx *Context) NewDBMainClient() (*database.Client, error) {
	return ctx.NewMariaDBClient(
		"DBMain",
		ctx.Config.DBMain.Host,
		ctx.Config.DBMain.Port,
		ctx.Config.DBMain.User,
		ctx.Config.DBMain.Password,
		ctx.Config.DBMain.Database,
		ctx.Config.App.IsDebug(), 
	)
}


func (ctx *Context) NewDBMongoClient() (*mongodb.Client, error) {
	return ctx.NewMongoClient()
}
