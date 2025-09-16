package model

import (
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	Id                 uuid.UUID `gorm:"column:id;primary_key;index"`
	BusinessID         uuid.UUID `gorm:"column:business_id"`
	Area               int       `gorm:"column:area"`
	Machines           int       `gorm:"column:machines"`
	Workers            int       `gorm:"column:workers"`
	Receipt            string    `gorm:"column:receipt"`
	DateInfo           string    `gorm:"column:date_info"`
	LicenseIssuedOn    string    `gorm:"column:license_issued_on"`
	LicenseIssuedUntil string    `gorm:"column:license_issued_until"`
}

func (Transaction) TableName() string {
	return "transaction"
}

func (a *Transaction) BeforeCreate(*gorm.DB) (err error) {
	if uuid.Equal(a.Id, uuid.Nil) {
		a.Id = uuid.NewV4()
	}
	return nil
}
