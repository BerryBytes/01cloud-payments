package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"
)

type Deduction struct {
	gorm.Model
	Name          string    `gorm:"not null" json:"name"`
	Value         uint      `gorm:"not null" json:"value"`
	IsPercent     bool      `gorm:"default:true" json:"is_percent"`
	Country       string    `gorm:"null" json:"country"`
	Description   string    `gorm:"null" json:"description"`
	Attributes    string    `gorm:"null" json:"attributes"`
	EffectiveDate time.Time `gorm:"null" json:"date"`
}

func (d *DBStruct) CreateDeduction(data Deduction) (Deduction, error) {
	err = d.db.Model(&Deduction{}).Create(&data).Error
	if err != nil {
		return Deduction{}, err
	}
	return data, nil
}

func (d *DBStruct) FilterDeduction(page, size uint64, q, sortColumn, sortDirection string) ([]Deduction, int64, error) {
	deductions := []Deduction{}
	f := d.db.Model(&Deduction{})
	count := 0
	f = f.Where("lower(country) LIKE lower(?) OR lower(name) LIKE lower(?)", "%"+q+"%", "%"+q+"%")
	err = f.
		Order(sortColumn + " " + sortDirection).
		Limit(size).
		Offset(size * (page - 1)).
		Find(&deductions).Error
	if err != nil {
		return []Deduction{}, 0, err
	}
	f.Count(&count)
	return deductions, int64(count), nil
}

func (d *DBStruct) FindByIdDeduction(pid uint) (Deduction, error) {
	data := Deduction{}
	err = d.db.Model(&Deduction{}).Where("id = ?", pid).Take(&data).Error
	if err != nil {
		return Deduction{}, err
	}
	return data, nil
}

func (d *DBStruct) FindByCountryDeduction(country string) (Deduction, error) {
	data := Deduction{}
	err = d.db.Model(&Deduction{}).Where("country= ?", country).Take(&data).Error
	if err != nil {
		return Deduction{}, err
	}
	return data, nil
}

func (d *DBStruct) UpdateDeduction(data Deduction) (Deduction, error) {

	err = d.db.Model(&Deduction{}).Update(&data).Error
	if err != nil {
		return Deduction{}, err
	}
	return data, nil
}

func (d *DBStruct) DeleteDeduction(pid uint) (int64, error) {
	result := d.db.Model(&Deduction{}).Where("id = ?", pid).Take(&Deduction{}).Delete(&Deduction{})
	if result.Error != nil {
		if gorm.IsRecordNotFoundError(result.Error) {
			return 0, errors.New("Deduction  not found")
		}
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
