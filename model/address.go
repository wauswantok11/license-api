package model

import (
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Address struct {
	gorm.Model
	Id            uuid.UUID `gorm:"column:id;primary_key;index"`
	HouseNo       string    `gorm:"column:house_no;size:255"`
	Soi           *string   `gorm:"column:soi;size:255"`
	Village       *string   `gorm:"column:village;size:255"`
	Street        *string   `gorm:"column:street;size:255"`
	ZipcodeId     uuid.UUID `gorm:"column:zipcode_id;size:50;"`
	Zipcode       Zipcode   `gorm:"->;foreignKey:ZipcodeId;references:UID"`
	AddressDetail string    `gorm:"column:address_detail;size:255"`
}

func (Address) TableName() string {
	return "addresses"
}

func (a *Address) BeforeCreate(*gorm.DB) (err error) {
	if uuid.Equal(a.Id, uuid.Nil) {
		a.Id = uuid.NewV4()
	}
	return nil
}
