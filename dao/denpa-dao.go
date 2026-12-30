package dao

import (
	"chatapp/base/appconfig"
	"chatapp/base/db"
	"chatapp/objects"
	"fmt"

	"gorm.io/gorm"
)

type DenpaDao interface {
	QueryAll() ([]*objects.Denpa, int, error)
}

type denpaDao struct {
	db *gorm.DB
}

func NewDenpaDao(config *appconfig.Config) DenpaDao {
	_db := db.NewMysql()
	err := _db.Init(config.DataBase.MySql.Url, config.DataBase.MySql.MaxIdleConns, config.DataBase.MySql.MaxOpenConns)
	if err != nil {
		fmt.Println("sql connection error: ", err)
	}
	return &denpaDao{db: _db.DB()}
}

func (dao *denpaDao) QueryAll() ([]*objects.Denpa, int, error) {
	var total int64
	if err := dao.db.Model(&denpaModel{}).Count(&total).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, 0, err
	}

	var models []denpaModel
	if err := dao.db.Order("singers, title").Find(&models).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, 0, err
	}

	var denpas []*objects.Denpa
	for _, model := range models {
		denpas = append(denpas, model.toObject())
	}
	return denpas, int(total), nil
}
