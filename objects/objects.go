package objects

import (
	"time"
)

type Message struct {
	Id      int       `json:"id"`
	Sender  *User     `json:"sender"`
	Time    time.Time `json:"time"`
	Content string    `json:"content"`
}

const (
	Unverified = iota //0
	Verified          //1
	Editor            //2
	Admin             //3
)

type User struct {
	Id         int    `json:"id"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Avatar     string `json:"avatar"`
	Permission int    `json:"permission"`
	FavoriteCharacter string `json:"favorite_character"`
	Bio        string `json:"bio"`
}

type Denpa struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Thumbnail string `json:"thumbnail"`
	Url       string `json:"url"`
	Singers   string `json:"singers"`
}
