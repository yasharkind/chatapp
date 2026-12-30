package dao

import (
	"chatapp/objects"
	"time"
)

type userModel struct {
	Id         int    `gorm:"column:id;primaryKey;autoIncrement"`
	Username   string `gorm:"column:username"`
	Password   string `gorm:"column:password"`
	Avatar     string `gorm:"column:avatar"`
	Permission string `gorm:"column:permission"`
	Bio        string `gorm:"column:bio"`
}

func (userModel) TableName() string {
	return "user"
}

func permissionToString(permission int) string {
	switch permission {
	case objects.Verified:
		return "verified"
	case objects.Editor:
		return "editor"
	case objects.Admin:
		return "admin"
	default:
		return "unverified"
	}
}

func permissionFromString(permission string) int {
	switch permission {
	case "verified":
		return objects.Verified
	case "editor":
		return objects.Editor
	case "admin":
		return objects.Admin
	default:
		return objects.Unverified
	}
}

func (u userModel) toObject() *objects.User {
	return &objects.User{
		Id:         u.Id,
		Username:   u.Username,
		Password:   u.Password,
		Avatar:     u.Avatar,
		Permission: permissionFromString(u.Permission),
		Bio:        u.Bio,
	}
}

type messageModel struct {
	Id       int       `gorm:"column:ID;primaryKey;autoIncrement"`
	SenderId int       `gorm:"column:sender_id"`
	Time     time.Time `gorm:"column:timestamp"`
	Content  string    `gorm:"column:content"`
}

func (messageModel) TableName() string {
	return "message"
}

type messageRow struct {
	Id         int       `gorm:"column:id"`
	SenderId   int       `gorm:"column:sender_id"`
	Time       time.Time `gorm:"column:timestamp"`
	Content    string    `gorm:"column:content"`
	UserId     int       `gorm:"column:user_id"`
	Username   string    `gorm:"column:username"`
	Password   string    `gorm:"column:password"`
	Avatar     string    `gorm:"column:avatar"`
	Permission string    `gorm:"column:permission"`
	Bio        string    `gorm:"column:bio"`
}

func (r messageRow) toObject() *objects.Message {
	return &objects.Message{
		Id: r.Id,
		Sender: &objects.User{
			Id:         r.UserId,
			Username:   r.Username,
			Password:   r.Password,
			Avatar:     r.Avatar,
			Permission: permissionFromString(r.Permission),
			Bio:        r.Bio,
		},
		Time:    r.Time,
		Content: r.Content,
	}
}

type denpaModel struct {
	Id        int    `gorm:"column:id;primaryKey;autoIncrement"`
	Title     string `gorm:"column:title"`
	Thumbnail string `gorm:"column:thumbnail"`
	Url       string `gorm:"column:url"`
	Singers   string `gorm:"column:singers"`
}

func (denpaModel) TableName() string {
	return "denpa"
}

func (d denpaModel) toObject() *objects.Denpa {
	return &objects.Denpa{
		Id:        d.Id,
		Title:     d.Title,
		Thumbnail: d.Thumbnail,
		Url:       d.Url,
		Singers:   d.Singers,
	}
}
