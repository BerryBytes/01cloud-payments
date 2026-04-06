package models

import "github.com/jinzhu/gorm"

type OrganizationPlan struct {
	gorm.Model
	Name   string `gorm:"size:255;not null;" json:"name"`
	Price  uint32 `gorm:"not null;" json:"price"`
	Active bool   `gorm:"not null;" json:"active"`
}

func (d *DBStruct) FindByIdOrganizationPlan(pid uint) (OrganizationPlan, error) {
	data := OrganizationPlan{}
	err = d.db.Model(&OrganizationPlan{}).Where("id = ?", pid).Take(&data).Error
	if err != nil {
		return OrganizationPlan{}, err
	}
	return data, nil
}
