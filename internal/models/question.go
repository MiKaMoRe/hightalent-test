package models

type Question struct {
	Base
	Text *string `gorm:"text" json:"text"`
}
