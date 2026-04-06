package models

import (
	"time"

	"github.com/jinzhu/gorm"
)

type PaymentHistory struct {
	gorm.Model
	Title         string       `gorm:"not null" json:"title"`
	Remarks       string       `gorm:"null" json:"remarks"`
	User          *User        `gorm:"foreignkey:UserID" json:"user"`
	UserID        uint         `gorm:"not null" json:"user_id"`
	Debit         float64      `gorm:"default:0" json:"debit"`  //Invoice
	Credit        float64      `gorm:"default:0" json:"credit"` //payment
	Balance       float64      `gorm:"default:0" json:"balance"`
	Invoice       *Invoice     `gorm:"foreignkey:InvoiceID" json:"invoice"`
	InvoiceID     uint         `gorm:"default:0" json:"invoice_id"`
	Transaction   *Transaction `gorm:"foreignkey:TransactionID" json:"transaction"`
	TransactionID uint         `gorm:"default:0" json:"transaction_id"`
	PromoID       uint         `gorm:"default:0" json:"promo_id"`
	Date          time.Time    `gorm:"null" json:"date"`
}

type PaymentHistoryTotal struct {
	Count        int     `json:"count"`
	DebitTotal   float64 `json:"debit_total"`
	CreditTotal  float64 `json:"credit_total"`
	TotalBalance float64 `json:"total_balance"`
}

func (d *DBStruct) FindPaymentHistoryByIIDAndUID(iid uint, uid uint) (PaymentHistory, error) {
	data := PaymentHistory{}
	err = d.db.Model(&PaymentHistory{}).Where("invoice_id = ? and user_id=?", iid, uid).Order("id desc").Take(&data).Error
	if err != nil {
		return PaymentHistory{}, err
	}
	return data, nil
}

func (d *DBStruct) CreatePaymentHistory(data PaymentHistory) (PaymentHistory, error) {
	err = d.db.Model(&PaymentHistory{}).Create(&data).Error
	if err != nil {
		return PaymentHistory{}, err
	}
	return data, nil
}

func (d *DBStruct) FindByUserIDPaymentHistory(uid uint, size, page uint64) ([]PaymentHistory, int64, error) {
	datas := []PaymentHistory{}
	count := 0
	f := d.db.Model(&PaymentHistory{}).Where("user_id = ?", uid)
	err = f.Order("id desc").Limit(size).
		Offset(size * (page - 1)).Find(&datas).Error
	if err != nil {
		return []PaymentHistory{}, 0, err
	}
	f.Count(&count)
	return datas, int64(count), nil
}

func (d *DBStruct) FindPaymentHistory(uid uint) (PaymentHistory, error) {
	data := PaymentHistory{}
	err = d.db.Model(&PaymentHistory{}).Where("user_id = ? and transaction_id > 0", uid).Order("id desc").Take(&data).Error
	if err != nil {
		return PaymentHistory{}, err
	}
	return data, nil
}
func (d *DBStruct) FindByPromoIDPaymentHistory(pid, uid uint) (PaymentHistory, error) {
	data := PaymentHistory{}
	err = d.db.Model(&PaymentHistory{}).Where("promo_id = ? and user_id = ?", pid, uid).Order("id desc").Take(&data).Error
	if err != nil {
		return PaymentHistory{}, err
	}
	return data, nil
}
func (d *DBStruct) FindByDatePaymentHistory(createdDate string, uid uint) (PaymentHistory, error) {
	data := PaymentHistory{}
	err = d.db.Model(&PaymentHistory{}).Where("date=?::timestamp and user_id=?", createdDate, uid).Order("id desc").Take(&data).Error
	if err != nil {
		return PaymentHistory{}, err
	}
	return data, nil
}
func (d *DBStruct) GetUserBalance(uid uint) float64 {
	data := PaymentHistory{}
	err = d.db.Model(&PaymentHistory{}).Where("user_id = ?", uid).Order("id desc").Take(&data).Error
	if err != nil {
		return 0
	}
	return data.Balance
}

func (d *DBStruct) FilterPaymentHistory(userID, page, size uint64, startdate, enddate, q, sortColumn, sortDirection string) ([]PaymentHistory, PaymentHistoryTotal, error) {
	paymenthistory := []PaymentHistory{}
	f := d.db.Model(&PaymentHistory{})
	if userID > 0 {
		f = f.Where("user_id= ? ", userID)
	}
	if len(startdate) != 0 && len(enddate) != 0 {
		f = f.Where("created_at BETWEEN ?::timestamp AND ?::timestamp", startdate, enddate)
	}
	f = f.Where("lower(title) LIKE lower(?)", "%"+q+"%")
	totalPayment := PaymentHistoryTotal{}
	err := f.Select("COUNT(*) as count, SUM(debit) as total_debit, SUM(credit) as total_credit, SUM(balance) as total_balance").Scan(&totalPayment).Error
	if err != nil {
		return []PaymentHistory{}, PaymentHistoryTotal{}, err
	}
	err = f.
		Order(sortColumn + " " + sortDirection).
		Limit(size).
		Offset(size * (page - 1)).
		Preload("User").
		Find(&paymenthistory).Error
	if err != nil {
		return []PaymentHistory{}, PaymentHistoryTotal{}, err
	}
	return paymenthistory, totalPayment, nil
}
