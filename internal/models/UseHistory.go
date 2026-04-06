package models

import (
	"github.com/jinzhu/gorm"
)

type UsageHistory struct {
	gorm.Model
	UserId         uint `gorm:"user_id" json:"user_id"`
	OrganizationId uint `gorm:"organization_id" json:"organization_id"`
	ProjectId      uint `gorm:"project_id" json:"project_id"`
	IsOperational  bool `gorm:"is_operational" json:"is_operational"`
}

func (d *DBStruct) GetProjectUsageHistory(pid uint, startdate, enddate string) ([]UsageHistory, error) {
	datas := []UsageHistory{}
	err := d.db.Model(&UsageHistory{}).Where("project_id=? AND created_at BETWEEN ?::timestamp AND ?::timestamp", pid, startdate, enddate).Order("id desc").Find(&datas).Error
	if err != nil {
		return datas, err
	}
	return datas, err
}
