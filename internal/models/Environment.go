package models

import "github.com/jinzhu/gorm"

type Environment struct {
	gorm.Model
	Name string `gorm:"size:255;not null;" json:"name"`
}

func (d *DBStruct) FindAllEnvironment(userID uint) ([]Environment, error) {
	datas := []Environment{}
	err = d.db.Model(&Environment{}).Where("application_id IN (select id from applications where deleted_at is null and project_id IN (select id from projects where deleted_at is null and user_id = ?))", uint64(userID)).Find(&datas).Error
	if err != nil {
		return []Environment{}, err
	}
	return datas, err
}
