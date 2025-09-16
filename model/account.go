package model

import (
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Account struct {
	gorm.Model
	Id               uuid.UUID `gorm:"column:id;primary_key;index"`
	AccountTitleTH   *string   `gorm:"column:account_title_th"`
	FirstNameTH      *string   `gorm:"column:first_name_th"`
	MiddleNameTH     *string   `gorm:"column:middle_name_th"`
	LastNameTH       *string   `gorm:"column:last_name_th"`
	IdCardType       string    `gorm:"column:id_card_type"`
	IdCardNum        string    `gorm:"column:id_card_num"`
	HashedIdCardNum  string    `gorm:"column:hash_id_card_num"`
	EncryptIdCardNum string    `gorm:"column:encrypt_id_card_num"`
	CreatedBy        *string   `gorm:"column:created_by"`
	UpdatedBy        *string   `gorm:"column:updated_by"`
}

func (Account) TableName() string {
	return "accounts"
}

func (a *Account) BeforeCreate(*gorm.DB) (err error) {
	if uuid.Equal(a.Id, uuid.Nil) {
		a.Id = uuid.NewV4()
	}
	return nil
}
