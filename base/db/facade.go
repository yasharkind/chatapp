package db

import (
	"chatapp/base/appconfig"
	"log"

	"gorm.io/gorm"
)

var (
	msql *mySqlDB
)

func Init(config *appconfig.Config) {
	msql = NewMysql()

	msqlCfg := config.DataBase.MySql
	err := msql.Init(msqlCfg.Url, msqlCfg.MaxIdleConns, msqlCfg.MaxOpenConns)
	if err != nil {
		log.Panicf("Mysql init failed: %s", err.Error())
	}
}

func Close() {
	msql.Close()
}

func MySqlDao() *gorm.DB {
	if msql == nil {
		return nil
	}
	return msql.DB()
}
