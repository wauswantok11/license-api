package model

import (
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Zipcode struct {
	gorm.Model
	Id              uuid.UUID `gorm:"column:id;primary_key;index"`
	District        string    `gorm:"column:district;size:255"`
	SubDistrict     string    `gorm:"column:subdistrict;size:255"`
	Province        string    `gorm:"column:province;size:255"`
	DistrictCode    string    `gorm:"column:district_code;size:255"`
	SubDistrictCode string    `gorm:"column:subdistrict_code;size:255"`
	ProvinceCode    string    `gorm:"column:province_code;size:255"`
	Zipcode         string    `gorm:"column:zipcode;size:50"`
}

func (Zipcode) TableName() string {
	return "zipcode"
}

func (a *Zipcode) BeforeCreate(*gorm.DB) (err error) {
	if uuid.Equal(a.Id, uuid.Nil) {
		a.Id = uuid.NewV4()
	}
	return nil
}
