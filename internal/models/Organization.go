package models

import (
	"time"

	"github.com/jinzhu/gorm"
)

type Organization struct {
	gorm.Model
	Name               string            `gorm:"size:255;not null;" json:"name"`
	Description        string            `gorm:"null;" json:"description"`
	Domain             string            `gorm:"null;" json:"domain"`
	Image              string            `gorm:"null;" json:"image"`
	User               *User             `gorm:"foreignkey:UserID;null" json:"user"`
	UserID             uint64            `gorm:"null;" json:"user_id"`
	OrganizationPlan   *OrganizationPlan `gorm:"foreignkey:OrganizationPlanID" json:"organization_plan,omitempty"`
	OrganizationPlanID uint64            `gorm:"not null" json:"organization_plan_id"`
}

func (d *DBStruct) FindByUserOrganization(uid uint, startDate, endDate time.Time) ([]Organization, error) {
	dataList := []Organization{}
	d.db.Raw("select * from organizations WHERE organizations.id IN (select id from organizations where user_id=?) and (organizations.deleted_at BETWEEN ?::timestamp AND ?::timestamp or organizations.deleted_at is null)", uid, startDate, endDate).Scan(&dataList)
	return dataList, nil
}
