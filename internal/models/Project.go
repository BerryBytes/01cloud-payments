package models

import (
	"time"

	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
)

type Project struct {
	gorm.Model
	Name           string         `gorm:"size:255;not null;" json:"name"`
	ProjectCode    string         `gorm:"size:5;null;" json:"project_code"`
	Region         string         `gorm:"size:127;null;" json:"region"` // Global or Regional
	Logging        postgres.Jsonb `json:"logging"`                      // blank for default Logging
	Monitoring     postgres.Jsonb `json:"monitoring"`                   // blank for default Monitoring
	BaseDomain     string         `gorm:"size:127;null;" json:"base_domain"`
	DedicatedLb    bool           `gorm:"default:false;" json:"dedicated_lb"`
	OptimizeCost   bool           `gorm:"default:false;" json:"optimize_cost"`
	Active         bool           `gorm:"not null;" json:"active"`
	Subscription   *Subscription  `gorm:"foreignkey:SubscriptionID" json:"subscription,omitempty"`
	SubscriptionID uint64         `gorm:"not null" json:"subscription_id"`
	Image          string         `gorm:"null" json:"image,omitempty"`
	User           *User          `gorm:"foreignkey:UserID" json:"user,omitempty"`
	UserID         uint64         `gorm:"not null" json:"user_id"`
	OrganizationId uint64         `gorm:"default:0" json:"organization_id"`
	UsageQuota     postgres.Jsonb `json:"usage_quota"`
}
type Response struct {
	Success int         `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Count   int         `json:"count,omitempty"`
	Page    int         `json:"page,omitempty"`
	Size    int         `json:"size,omitempty"`
	Total   interface{} `json:"total,omitempty"`
}

func (d *DBStruct) FindAllByUser(userID uint, startDate, endDate time.Time) ([]Project, error) {
	dataList := []Project{}
	d.db.Raw("select * from projects WHERE projects.id IN (select id from projects where user_id=?) and (projects.deleted_at BETWEEN ?::timestamp AND ?::timestamp or projects.deleted_at is null) and (projects.organization_id=0)", userID, startDate, endDate).Scan(&dataList)
	return dataList, nil
}
