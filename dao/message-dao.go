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

type MessageDao interface {
	Create(message objects.Message) (int, error)
	DeleteById(id int) error
	QueryAll(offset int, limit int) ([]*objects.Message, int, error)
	QueryByLimitOffset(limit int, offset int) ([]*objects.Message, int, error)
	FindById(id int) (*objects.Message, error)
	UpdateById(id int, msg objects.Message) (*objects.Message, error)
}

type messageDao struct {
	db *gorm.DB
}

func NewMessageDao(config *appconfig.Config) MessageDao {
	_db := db.NewMysql()
	err := _db.Init(config.DataBase.MySql.Url, config.DataBase.MySql.MaxIdleConns, config.DataBase.MySql.MaxOpenConns)
	if err != nil {
		fmt.Println("sql connection error: ", err)
	}
	return &messageDao{db: _db.DB()}
}

func (dao *messageDao) Create(message objects.Message) (int, error) {
	model := messageModel{
		SenderId: message.Sender.Id,
		Time:     message.Time,
		Content:  message.Content,
	}
	if err := dao.db.Create(&model).Error; err != nil {
		fmt.Println("create error: ", err)
		return -1, err
	}

	return model.Id, nil
}

func (dao *messageDao) DeleteById(id int) error {
	result := dao.db.Where("ID = ?", id).Delete(&messageModel{})
	if result.Error != nil {
		fmt.Println("delete error: ", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		fmt.Println("delete error: ", id, " not found")
	}
	return nil
}

func (dao *messageDao) queryWithSender(limit int, offset int, id *int) ([]*objects.Message, error) {
	query := dao.db.Table("message").
		Select("message.ID AS id, message.sender_id AS sender_id, message.timestamp AS timestamp, message.content AS content, u.id AS user_id, u.username AS username, u.password AS password, u.avatar AS avatar, u.permission AS permission, u.bio AS bio").
		Joins("JOIN user AS u ON u.ID = message.sender_id")

	if id != nil {
		query = query.Where("message.ID = ?", *id).Limit(1)
	} else {
		query = query.Order("message.ID DESC").Limit(limit).Offset(offset)
	}

	var rows []messageRow
	if err := query.Scan(&rows).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, err
	}

	var messages []*objects.Message
	for _, row := range rows {
		messages = append(messages, row.toObject())
	}
	return messages, nil
}

func (dao *messageDao) QueryAll(offset int, limit int) ([]*objects.Message, int, error) {
	var total int64
	if err := dao.db.Table("message").Count(&total).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, 0, err
	}

	messages, err := dao.queryWithSender(limit, offset, nil)
	if err != nil {
		return nil, 0, err
	}
	return messages, int(total), nil
}

func (dao *messageDao) QueryByLimitOffset(limit int, offset int) ([]*objects.Message, int, error) {
	var total int64
	if err := dao.db.Table("message").Count(&total).Error; err != nil {
		fmt.Println("Query error: ", err)
		return nil, 0, err
	}

	messages, err := dao.queryWithSender(limit, offset, nil)
	if err != nil {
		return nil, 0, err
	}
	return messages, int(total), nil
}

func (dao *messageDao) FindById(id int) (*objects.Message, error) {
	messages, err := dao.queryWithSender(0, 0, &id)
	if err != nil {
		log.Println("Query error: ", err)
		return nil, err
	}
	if len(messages) == 0 {
		log.Println("Query error: ", id, " not found")
		return nil, errors.New("404 not found")
	}
	return messages[0], nil
}

func (dao *messageDao) UpdateById(id int, msg objects.Message) (*objects.Message, error) {
	result := dao.db.Model(&messageModel{}).Where("ID = ?", id).Update("content", msg.Content)
	if result.Error != nil {
		log.Println("update error: ", result.Error)
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		log.Println("update error: ", id, " not found")
	}

	return &msg, nil
}
