package models

import (
	"errors"
	"time"

	"github.com/jinzhu/gorm"
)

type Invoice struct {
	gorm.Model
	Title        string         `gorm:"null" json:"title"`
	Remarks      string         `gorm:"null" json:"remarks"`
	User         *User          `gorm:"foreignkey:UserID" json:"user"`
	UserID       uint           `gorm:"not null" json:"user_id"`
	StartDate    time.Time      `gorm:"not null" json:"start_date"`
	EndDate      time.Time      `gorm:"not null" json:"end_date"`
	SubTotal     float64        `gorm:"default:0" json:"sub_total"`
	PromoAmount  float64        `gorm:"default:0" json:"promo_amount"`
	DeductAmount float64        `gorm:"default:0" json:"deduct_amount"`
	TotalCost    float64        `gorm:"default:0" json:"total_cost"`
	PromoCode    *PromoCode     `gorm:"foreignkey:PromoCodeID" json:"promocode"`
	PromoCodeID  uint           `gorm:"default:0" json:"promo_code_id"`
	Deduction    *Deduction     `gorm:"foreignkey:DeductionID" json:"deduction"`
	DeductionID  uint           `gorm:"default:0" json:"deduction_id"`
	IsPaid       bool           `gorm:"default:false" json:"is_paid"`
	InvoiceItems []InvoiceItems `gorm:"ForeignKey:InvoiceID" json:"invoice_items"`
}

func (d *DBStruct) CreateInvoice(data Invoice) (Invoice, error) {
	err = d.db.Model(&Invoice{}).Create(&data).Error
	if err != nil {
		return Invoice{}, err
	}
	return data, nil
}

type InvoiceTotal struct {
	Count                int     `json:"count"`
	TotalInvoiceSubTotal float64 `json:"total_invoice_sub_total"`
	TotalPromoAmount     float64 `json:"total_promo_amount"`
	TotalDeductAmount    float64 `json:"total_deduct_amount"`
	TotalInvoiceCost     float64 `json:"total_invoice_cost"`
}

func (d *DBStruct) FilterInvoiceByStatus(userID, page, size uint64, status, startdate, enddate, q, sortColumn, sortDirection string) ([]Invoice, InvoiceTotal, error) {
	invoices := []Invoice{}
	f := d.db.Model(&Invoice{})
	if status == "true" {
		f = f.Where("is_paid = ? ", true)
	}
	if status == "false" {
		f = f.Where("is_paid = ? ", false)
	}
	if userID > 0 {
		f = f.Where("user_id= ? ", userID)
	}
	if len(startdate) != 0 && len(enddate) != 0 {
		f = f.Where("created_at BETWEEN ?::timestamp AND ?::timestamp", startdate, enddate)
	}
	f = f.Where("lower(title) LIKE lower(?) OR lower(remarks) LIKE lower(?)", "%"+q+"%", "%"+q+"%")
	invoiceTotal := InvoiceTotal{}
	totalQuery := "COUNT(*) as count, SUM(sub_total) as total_invoice_sub_total, SUM(promo_amount) as total_promo_amount," +
		"SUM(deduct_amount) as total_deduct_amount, SUM(total_cost) as total_invoice_cost"
	err := f.Select(totalQuery).Scan(&invoiceTotal).Error
	if err != nil {
		return []Invoice{}, InvoiceTotal{}, err
	}
	err = f.
		Order(sortColumn + " " + sortDirection).
		Limit(size).
		Offset(size * (page - 1)).
		Preload("User").Preload("InvoiceItems").Preload("Deduction").Preload("PromoCode").
		Find(&invoices).Error
	if err != nil {
		return []Invoice{}, InvoiceTotal{}, err
	}
	return invoices, invoiceTotal, nil
}

func (d *DBStruct) FindByIdInvoice(pid uint) (Invoice, error) {
	data := Invoice{}
	err = d.db.Model(&Invoice{}).Preload("InvoiceItems").Preload("Deduction").Preload("PromoCode").Where("id = ?", pid).Find(&data).Error
	if err != nil {
		return Invoice{}, err
	}
	return data, nil
}

func (d *DBStruct) FindByUserIdInvoice(pid uint) (Invoice, error) {
	data := Invoice{}
	err = d.db.Model(&Invoice{}).Where("user_id = ?", pid).Order("id desc").Take(&data).Error
	if err != nil {
		return Invoice{}, err
	}
	return data, nil
}

func (d *DBStruct) FindByUserIdLastPaidInvoice(pid uint) (Invoice, error) {
	data := Invoice{}
	err = d.db.Model(&Invoice{}).Where("user_id = ?", pid).Order("id desc").Take(&data).Error
	if err != nil {
		return Invoice{}, err
	}
	return data, nil
}
func (d *DBStruct) UpdateInvoice(data Invoice) (Invoice, error) {
	err = d.db.Model(&Invoice{}).Where("id = ?", data.ID).Update(&data).Error
	if err != nil {
		return Invoice{}, err
	}
	return data, nil
}

func (d *DBStruct) DeleteInvoice(id uint) (int64, error) {
	result := d.db.Model(&Invoice{}).Where("id = ?", id).Take(&Invoice{}).Delete(&Invoice{})
	if result.Error != nil {
		if gorm.IsRecordNotFoundError(result.Error) {
			return 0, errors.New("Invoice not found")
		}
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
