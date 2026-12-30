package dao

import (
	"chatapp/base/appconfig"
	"chatapp/base/db"
	"chatapp/objects"
	"errors"
	"fmt"
	"log"

	"gorm.io/gorm"
)

type UserDao interface {
	Create(user objects.User) (int, error)
	DeleteById(id int) error
	QueryAll(offset int, limit int) ([]*objects.User, int, error)
	FindById(id int) (*objects.User, error)
	UpdateById(id int, user objects.User) (*objects.User, error)
	FindByUsernameAndPassword(username string, password string) (*objects.User, error)
	ExistsByUsername(username string) bool
}

type userDao struct {
	db *gorm.DB
}

func NewUserDao(config *appconfig.Config) UserDao {
	_db := db.NewMysql()
	err := _db.Init(config.DataBase.MySql.Url, config.DataBase.MySql.MaxIdleConns, config.DataBase.MySql.MaxOpenConns)
	if err != nil {
		fmt.Println("sql connection error: ", err)
	}
	return &userDao{db: _db.DB()}
}

func (dao *userDao) Create(user objects.User) (int, error) {
	model := userModel{
		Username:   user.Username,
		Password:   user.Password,
		Avatar:     user.Avatar,
		Permission: permissionToString(user.Permission),
		Bio:        user.Bio,
	}
	if err := dao.db.Create(&model).Error; err != nil {
		fmt.Println("create error: ", err)
		return -1, err
	}

	return model.Id, nil
}

func (dao *userDao) DeleteById(id int) error {
	result := dao.db.Where("id = ?", id).Delete(&userModel{})
	if result.Error != nil {
		fmt.Println("delete error: ", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		fmt.Println("delete error: ", id, " not found")
	}
	return nil
}

func (dao *userDao) QueryAll(offset int, limit int) ([]*objects.User, int, error) {
	var total int64
	if err := dao.db.Model(&userModel{}).Count(&total).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, 0, err
	}

	var models []userModel
	if err := dao.db.Limit(limit).Offset(offset).Find(&models).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, 0, err
	}

	var users []*objects.User

	for _, model := range models {
		users = append(users, model.toObject())
	}
	return users, int(total), nil
}

func (dao *userDao) FindById(id int) (*objects.User, error) {
	var model userModel
	err := dao.db.Where("id = ?", id).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println("Query error: ", id, " not found")
		return nil, errors.New("404 not found")
	}
	if err != nil {
		log.Println("Query error: ", err)
		return nil, err
	}
	return model.toObject(), nil
}

func (dao *userDao) UpdateById(id int, user objects.User) (*objects.User, error) {
	result := dao.db.Model(&userModel{}).Where("id = ?", id).Updates(map[string]interface{}{
		"username":   user.Username,
		"password":   user.Password,
		"avatar":     user.Avatar,
		"permission": permissionToString(user.Permission),
		"bio":        user.Bio,
	})
	if result.Error != nil {
		log.Println("update error: ", result.Error)
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		log.Println("update error: ", id, " not found")
	}

	return &user, nil
}

func (dao *userDao) ExistsByUsername(username string) bool {
	var count int64
	if err := dao.db.Model(&userModel{}).Where("username = ?", username).Count(&count).Error; err != nil {
		log.Println("ExistsByUsername error: ", err)
		return false
	}
	return count > 0
}

func (dao *userDao) FindByUsernameAndPassword(username string, password string) (*objects.User, error) {
	var model userModel
	err := dao.db.Where("username = ? AND password = ?", username, password).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println("Query error: ", username, " with ", password, " does not exist!")
		return nil, errors.New("404 not found")
	}
	if err != nil {
		fmt.Println("FindByUsernameAndPassword error: ", err)
		return nil, err
	}
	return model.toObject(), nil
}
