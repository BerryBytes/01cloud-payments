package models

import (
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
)

type Subscription struct {
	gorm.Model
	Name         string         `gorm:"size:255;not null;" json:"name"`
	Price        uint32         `gorm:"not null;" json:"price"`
	Active       bool           `gorm:"not null;" json:"active"`
	PriceList    postgres.Jsonb `json:"price_list"`
	DataTransfer uint64         `gorm:"not null;" json:"data_transfer"`
}

func (d *DBStruct) FindSubscription(pid uint) (Subscription, error) {
	data := Subscription{}
	err = d.db.Model(&Subscription{}).
		Where("id = ?", pid).
		Take(&data).Error
	if err != nil {
		return Subscription{}, err
	}
	return data, nil
}
