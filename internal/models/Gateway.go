package models

import (
	"errors"
	"net/http"

	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
)

type Gateway struct {
	gorm.Model
	Name        string         `gorm:"not null" json:"name"`
	Code        string         `gorm:"not null" json:"code" `
	Icon        string         `gorm:"null" json:"icon" `
	Description string         `gorm:"null" json:"description" `
	Country     string         `gorm:"null" json:"country" `
	InitUrl     string         `gorm:"not null" json:"init_url"`
	PaymentUrl  string         `gorm:"not null" json:"payment_url"`
	SuccessUrl  string         `gorm:"not null" json:"success_url"`
	FailureUrl  string         `gorm:"not null" json:"failure_url"`
	Active      bool           `gorm:"default:true" json:"active"`
	Key         postgres.Jsonb `gorm:"not null" json:"key"`
}

type GatewayResponse struct {
	TransID     uint
	RefID       string
	PaymentMode string
	PayLoad     string
}

type GatewayInterface interface {
	GetForm(transaction Transaction) (map[string]interface{}, error)
	ParseSuccess(r *http.Request) (GatewayResponse, error)
	ParseFailure(r *http.Request) (GatewayResponse, error)
}

var err error

func (d *DBStruct) CreateGateway(data Gateway) (Gateway, error) {
	err = d.db.Model(&Gateway{}).Create(&data).Error
	if err != nil {
		return Gateway{}, err
	}
	return data, nil
}

func (d *DBStruct) FindAllGateway() ([]Gateway, error) {
	datas := []Gateway{}
	err = d.db.Model(&Gateway{}).Order("id desc").Find(&datas).Error
	if err != nil {
		return []Gateway{}, err
	}
	return datas, nil
}

func (d *DBStruct) FindActiveGateway() ([]Gateway, error) {
	datas := []Gateway{}
	err = d.db.Model(&Gateway{}).Where("active = ?", true).Order("id desc").Find(&datas).Error
	if err != nil {
		return []Gateway{}, err
	}
	return datas, nil
}

func (d *DBStruct) FindByIdGateway(pid uint) (Gateway, error) {
	data := Gateway{}
	err = d.db.Model(&Gateway{}).Where("id = ?", pid).Take(&data).Error
	if err != nil {
		return Gateway{}, err
	}
	return data, nil
}

func (d *DBStruct) FindByCodeGateway(code string) (Gateway, error) {
	data := Gateway{}
	err = d.db.Model(&Gateway{}).Where("code = ?", code).Take(&data).Error
	if err != nil {
		return Gateway{}, err
	}
	return data, nil
}

func (d *DBStruct) UpdateGateway(data Gateway) (Gateway, error) {
	gateway := map[string]interface{}{
		"active": data.Active,
	}
	if data.InitUrl != "" {
		gateway["init_url"] = data.InitUrl
	}
	if data.Name != "" {
		gateway["name"] = data.Name
	}
	if data.Icon != "" {
		gateway["icon"] = data.Icon
	}
	if data.SuccessUrl != "" {
		gateway["success_url"] = data.SuccessUrl
	}
	if data.FailureUrl != "" {
		gateway["failure_url"] = data.FailureUrl
	}
	if data.PaymentUrl != "" {
		gateway["payment_url"] = data.PaymentUrl
	}
	if data.Description != "" {
		gateway["description"] = data.Description
	}
	if data.Code != "" {
		gateway["code"] = data.Code
	}
	if data.Country != "" {
		gateway["country"] = data.Country
	}
	if data.Key.RawMessage != nil {
		gateway["key"] = data.Key
	}
	err = d.db.Model(&Gateway{}).Where("id = ?", data.ID).Updates(gateway).Error
	if err != nil {
		return Gateway{}, err
	}
	return data, nil
}

func (d *DBStruct) DeleteGateway(pid uint) (int64, error) {
	result := d.db.Model(&Gateway{}).Where("id = ?", pid).Take(&Gateway{}).Delete(&Gateway{})
	if result.Error != nil {
		if gorm.IsRecordNotFoundError(result.Error) {
			return 0, errors.New("gateway not found")
		}
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
