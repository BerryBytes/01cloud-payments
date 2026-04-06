package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"
)

type PromoCode struct {
	gorm.Model
	Title      string `gorm:"not null" json:"title"`
	Code       string `gorm:"not null" json:"code"`
	IsPercent  bool   `gorm:"not null;default:false" json:"is_percent"`
	Discount   uint   `gorm:"not null;default:0" json:"discount"`
	ExpiryDate string `gorm:"null" json:"expiry_date"`
	Limit      uint   `gorm:"not null;default:1" json:"limit"`
	Count      uint   `gorm:"not null;default:0" json:"count"`
	Active     bool   `gorm:"not null;default:false" json:"active"`
}

func (data *PromoCode) Prepare() {
	data.ID = 0
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
	data.Count = 0
}

func (p PromoCode) Validate() error {
	if p.Title == "" {
		return errors.New("title required")
	}
	if p.Code == "" {
		return errors.New("code required")
	}
	if len(p.Code) < 5 {
		return errors.New("code must be at least 5 digits")
	}
	if p.Discount == 0 {
		return errors.New("discount required")
	}
	if p.IsPercent && p.Discount > 100 {
		return errors.New("discount percent should not exceed 100")
	}
	return nil
}

func (p PromoCode) UpdateValidate() error {
	if p.Code != "" {
		if len(p.Code) < 5 {
			return errors.New("code must be at least 5 digits")
		}
	}
	if p.IsPercent && p.Discount > 100 {
		return errors.New("discount percent should not exceed 100")
	}
	return nil
}

func (d *DBStruct) IsPromocodeExists(code string, id uint) bool {
	count := 0
	d.db.Model(&PromoCode{}).Where("id != ? and code = ?", id, code).Count(&count)
	return count > 0
}

func (d *DBStruct) CreatePromocode(data PromoCode) (PromoCode, error) {
	err = d.db.Model(&PromoCode{}).Create(&data).Error
	if err != nil {
		return PromoCode{}, err
	}
	return data, nil
}

type PromoCodeTotal struct {
	Count         int     `json:"count"`
	TotalDiscount float64 `json:"total_discount"`
}

func (d *DBStruct) FindPromocodeFilterByStatus(status string, page uint64, size uint64, q string, sortColumn string, sortDirection string) ([]PromoCode, PromoCodeTotal, error) {
	promocodes := []PromoCode{}
	f := d.db.Model(&PromoCode{})
	if status == "true" {
		f = f.Where("active = ? ", true)
	}
	if status == "false" {
		f = f.Where("active = ? ", false)
	}
	f = f.Where("lower(title) LIKE lower(?) OR lower(code) LIKE lower(?)", "%"+q+"%", "%"+q+"%")
	promoCodeTotal := PromoCodeTotal{}
	err := f.Select("COUNT(*) count, SUM(discount) as total_discount").Where("is_percent = false").Scan(&promoCodeTotal).Error
	if err != nil {
		return []PromoCode{}, PromoCodeTotal{}, err
	}
	err = f.
		Order(sortColumn + " " + sortDirection).
		Limit(size).
		Offset(size * (page - 1)).
		Find(&promocodes).Error
	if err != nil {
		return []PromoCode{}, PromoCodeTotal{}, err
	}
	return promocodes, promoCodeTotal, nil
}

func (d *DBStruct) FindByIdPromocode(pid uint) (PromoCode, error) {
	data := PromoCode{}
	err = d.db.Model(&PromoCode{}).Where("id = ?", pid).Take(&data).Error
	if err != nil {
		return PromoCode{}, err
	}
	return data, nil
}
func (d *DBStruct) FindByPromoCode(promocode string) (PromoCode, error) {
	data := PromoCode{}
	err = d.db.Model(&PromoCode{}).Where(`code = ? and expiry_date >= ? and count < "limit" and active=true`, promocode, time.Now()).Take(&data).Error
	if err != nil {
		return PromoCode{}, err
	}
	return data, nil
}

func (d *DBStruct) UpdatePromocode(data PromoCode) (PromoCode, error) {
	promocode := map[string]interface{}{
		"is_percent":  data.IsPercent,
		"active":      data.Active,
		"expiry_date": data.ExpiryDate,
	}
	if data.Title != "" {
		promocode["title"] = data.Title
	}
	if data.Code != "" {
		promocode["code"] = data.Code
	}
	if data.Discount != 0 {
		promocode["discount"] = data.Discount
	}
	if data.Limit != 0 {
		promocode["limit"] = data.Limit
	}
	if data.Count != 0 {
		promocode["count"] = data.Count
	}
	err = d.db.Model(&PromoCode{}).Where("id= ?", data.ID).Updates(promocode).Error
	if err != nil {
		return PromoCode{}, err
	}
	return data, nil
}

func (d *DBStruct) DeletePromocode(pid uint) (int64, error) {
	result := d.db.Model(&PromoCode{}).Where("id = ?", pid).Take(&PromoCode{}).Delete(&PromoCode{})
	if result.Error != nil {
		if gorm.IsRecordNotFoundError(result.Error) {
			return 0, errors.New("promocode not found")
		}
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
