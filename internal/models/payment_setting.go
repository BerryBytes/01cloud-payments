package models

import (
	"errors"
	"regexp"
	"time"

	"github.com/jinzhu/gorm"
)

type PaymentSetting struct {
	gorm.Model
	User              *User   `gorm:"foreignkey:UserID" json:"user"`
	UserID            uint    `gorm:"not null" json:"user_id"`
	Country           string  `gorm:"not null" json:"country"`
	State             string  `gorm:"null" json:"state"`
	City              string  `gorm:"null" json:"city"`
	Street            string  `gorm:"null" json:"street"`
	PostalCode        string  `gorm:"null" json:"postal_code"`
	Promocode         string  `gorm:"null" json:"promocode"`
	Discount          float64 `gorm:"null" json:"discount"`
	DiscountIsPercent bool    `gorm:"not null;default:false" json:"discount_is_percent"`
	EnableDiscount    *bool   `gorm:"default:false" json:"enable_discount"`
}

func (p *PaymentSetting) Validate() error {
	isStringAlphabetic := regexp.MustCompile(`^[a-zA-Z0-9 -,-]+$`).MatchString
	if p.City != "" {
		if !(isStringAlphabetic(p.City)) {
			return errors.New("alphabetic character only")
		}
	}
	if p.DiscountIsPercent && p.Discount > 100 {
		return errors.New("discount percent should not exceed 100")
	}
	return nil
}

func (d *DBStruct) CreatePaymentSetting(data PaymentSetting) (PaymentSetting, error) {
	dataExist, _ := d.FindByUserIDPaymentSetting(data.UserID)
	if data.Country != "" {
		_ = d.db.Model(&User{}).Where("id=?", data.UserID).Updates(map[string]interface{}{
			"address_updated": true,
		}).Error
	}
	if dataExist.ID != 0 {
		data.ID = dataExist.ID
		dataupdate, _ := d.UpdatePaymentSetting(data)
		return dataupdate, nil
	}
	err := d.db.Model(&PaymentSetting{}).Create(&data).Error
	if err != nil {
		return PaymentSetting{}, err
	}
	return data, nil
}
func (d *DBStruct) FindAllPaymentSetting() ([]PaymentSetting, error) {
	datas := []PaymentSetting{}
	err = d.db.Model(&PaymentSetting{}).Find(&datas).Error
	if err != nil {
		return []PaymentSetting{}, err
	}
	return datas, nil
}

func (d *DBStruct) FindByIdPaymentSetting(uid uint) (PaymentSetting, error) {
	data := PaymentSetting{}
	err = d.db.Model(&PaymentSetting{}).Where("id = ?", uid).Take(&data).Error
	if err != nil {
		return PaymentSetting{}, err
	}
	return data, nil
}
func (d *DBStruct) FindByUserIDPaymentSetting(uid uint) (PaymentSetting, error) {
	data := PaymentSetting{}
	err = d.db.Model(&PaymentSetting{}).Where("user_id = ?", uid).Take(&data).Error
	if err != nil {
		return PaymentSetting{}, err
	}
	return data, nil
}
func (d *DBStruct) UpdatePaymentSetting(paymentsetting PaymentSetting) (PaymentSetting, error) {
	payment := map[string]interface{}{}
	if paymentsetting.Promocode != "" {
		if paymentsetting.Promocode == "NA" {
			payment["promocode"] = ""
			paymentsetting.Promocode = ""
		} else {
			payment["promocode"] = paymentsetting.Promocode
		}
	}
	if paymentsetting.Country != "" {
		payment["country"] = paymentsetting.Country
	}
	if paymentsetting.City != "" {
		payment["city"] = paymentsetting.City
	}
	if paymentsetting.Street != "" {
		payment["street"] = paymentsetting.Street
	}
	if paymentsetting.State != "" {
		payment["state"] = paymentsetting.State
	}
	if paymentsetting.PostalCode != "" {
		payment["postal_code"] = paymentsetting.PostalCode
	}
	if paymentsetting.EnableDiscount != nil {
		payment["discount"] = paymentsetting.Discount
		payment["discount_is_percent"] = paymentsetting.DiscountIsPercent
		payment["enable_discount"] = paymentsetting.EnableDiscount
	}
	payment["enable_discount"] = paymentsetting.EnableDiscount
	payment["discount_is_percent"] = paymentsetting.DiscountIsPercent

	err = d.db.Model(&PaymentSetting{}).Where("id=?", paymentsetting.ID).Updates(payment).Error
	if err != nil {
		return PaymentSetting{}, err
	}
	return paymentsetting, nil
}
func (d *DBStruct) DeletePaymentSetting(pid uint) (int64, error) {
	result := d.db.Model(&PaymentSetting{}).Where("user_id = ?", pid).Take(&PaymentSetting{}).Delete(&PaymentSetting{})
	if result.Error != nil {
		if gorm.IsRecordNotFoundError(result.Error) {
			return 0, errors.New("PaymentSetting not found")
		}
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
func (data *PaymentSetting) FindPromocode(db *gorm.DB) (*PromoCode, error) {
	datas := PromoCode{}
	err = db.Model(&PromoCode{}).Where("code = ? and expiry_date > ?", data.Promocode, time.Now()).Find(&datas).Error
	if err != nil {
		return &PromoCode{}, err
	}
	return &datas, nil
}
