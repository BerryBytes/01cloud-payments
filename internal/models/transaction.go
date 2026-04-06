package models

import (
	"errors"

	"github.com/jinzhu/gorm"
)

type Transaction struct {
	gorm.Model
	Title       string   `gorm:"not null" json:"title"`
	User        *User    `gorm:"foreignkey:UserID" json:"user"`
	UserID      uint     `gorm:"not null" json:"user_id"`
	Amount      float64  `gorm:"not null" json:"amount"`
	Gateway     *Gateway `gorm:"foreignkey:GatewayID" json:"gateway"`
	GatewayID   uint     `gorm:"not null" json:"gateway_id"`
	RefrenceID  string   `gorm:"null" json:"ref_id"`
	PaymentMode string   `gorm:"null" json:"mode"`
	PayLoad     string   `gorm:"null" json:"pay_load"`
	Status      string   `gorm:"not null" json:"status"`
}

type TransactionTotal struct {
	Count              int     `json:"count"`
	TotalSuccessAmount float64 `json:"total_success_amount"`
}

func (d *DBStruct) CreateTransaction(data Transaction) (Transaction, error) {
	err = d.db.Model(&Transaction{}).Create(&data).Error
	if err != nil {
		return Transaction{}, err
	}
	return data, nil
}
func (d *DBStruct) FilterTransactionByStatus(userID, page, size uint64, status, startdate, enddate, q, sortColumn, sortDirection string) ([]Transaction, TransactionTotal, error) {
	transactions := []Transaction{}
	f := d.db.Model(&Transaction{})
	if len(status) > 0 {
		f = f.Where("status = ? ", status)
	}
	if userID > 0 {
		f = f.Where("user_id= ? ", userID)
	}
	if len(startdate) != 0 && len(enddate) != 0 {
		f = f.Where("created_at BETWEEN ?::timestamp AND ?::timestamp", startdate, enddate)
	}
	f = f.Where("lower(title) LIKE lower(?) OR lower(pay_load) LIKE lower(?)", "%"+q+"%", "%"+q+"%")
	totalTransaction := TransactionTotal{}
	err := f.Select("COUNT(*) as count, SUM(amount) as total_success_amount").Where("status = ?", "success").Scan(&totalTransaction).Error
	if err != nil {
		return []Transaction{}, TransactionTotal{}, err
	}
	err = f.
		Order(sortColumn + " " + sortDirection).
		Limit(size).
		Offset(size * (page - 1)).
		Preload("User").
		Find(&transactions).Error
	if err != nil {
		return []Transaction{}, TransactionTotal{}, err
	}
	return transactions, totalTransaction, nil
}

func (d *DBStruct) FindByIdTransaction(pid uint) (Transaction, error) {
	data := Transaction{}
	err = d.db.Model(&Transaction{}).Where("id = ?", pid).Take(&data).Error
	if err != nil {
		return Transaction{}, err
	}
	return data, nil
}

func (d *DBStruct) FindByInvoiceIdTransaction(pid uint) (Transaction, error) {
	data := Transaction{}
	err = d.db.Model(&Transaction{}).Where("invoice_id = ?", pid).Take(&data).Error
	if err != nil {
		return Transaction{}, err
	}
	return data, nil
}
func (d *DBStruct) UpdateTransaction(data Transaction) (Transaction, error) {
	err = d.db.Model(&Transaction{}).Where("id = ?", data.ID).Update(&data).Error
	if err != nil {
		return Transaction{}, err
	}
	return data, nil
}

func (d *DBStruct) DeleteTransaction(pid uint) (int64, error) {
	result := d.db.Model(&Transaction{}).Where("id = ?", pid).Take(&Transaction{}).Delete(&Transaction{})
	if result.Error != nil {
		if gorm.IsRecordNotFoundError(result.Error) {
			return 0, errors.New("promocode not found")
		}
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
