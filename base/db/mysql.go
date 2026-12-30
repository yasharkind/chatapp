package db

import (
	"database/sql"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type mySqlDB struct {
	db    *gorm.DB
	sqlDB *sql.DB
}

func NewMysql() *mySqlDB {
	return &mySqlDB{}
}

func (db *mySqlDB) Init(url string, MaxIdleCons int, MaxOpenCons int) error {
	gormDB, err := gorm.Open(mysql.Open(url+"?parseTime=true"), &gorm.Config{})
	if err != nil {
		return err
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(MaxIdleCons)
	sqlDB.SetMaxOpenConns(MaxOpenCons)

	db.db = gormDB
	db.sqlDB = sqlDB
	return nil
}

func (db *mySqlDB) Close() {
	if db.sqlDB != nil {
		db.sqlDB.Close()
	}
}

func (db *mySqlDB) DB() *gorm.DB {
	return db.db
}
