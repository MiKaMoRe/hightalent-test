package models

type Answer struct {
	Base
	QuestionID uint   `gorm:"not null;index" json:"question_id"`
	UserID     uint   `gorm:"not null;index" json:"user_id"`
	Text       string `gorm:"text" json:"text"`

	Questions *Question `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"question,omitempty"`
	Users     *User     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}
