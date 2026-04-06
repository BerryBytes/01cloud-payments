package models

import (
	"time"

	"github.com/jinzhu/gorm"
)

type Store interface {
	FindUserByID(uid uint) (User, error)

	CreatePaymentSetting(data PaymentSetting) (PaymentSetting, error)
	FindAllPaymentSetting() ([]PaymentSetting, error)
	FindByUserIDPaymentSetting(uid uint) (PaymentSetting, error)
	FindByIdPaymentSetting(uid uint) (PaymentSetting, error)
	UpdatePaymentSetting(data PaymentSetting) (PaymentSetting, error)
	DeletePaymentSetting(pid uint) (int64, error)

	CreateInvoice(data Invoice) (Invoice, error)
	FindByIdInvoice(uid uint) (Invoice, error)
	FilterInvoiceByStatus(userID, page, size uint64, status, startdate, enddate, q, sortColumn, sortDirection string) ([]Invoice, InvoiceTotal, error)
	FindByUserIdInvoice(pid uint) (Invoice, error)
	FindByUserIdLastPaidInvoice(pid uint) (Invoice, error)
	UpdateInvoice(data Invoice) (Invoice, error)
	DeleteInvoice(pid uint) (int64, error)

	CreatePromocode(data PromoCode) (PromoCode, error)
	IsPromocodeExists(code string, id uint) bool
	FindPromocodeFilterByStatus(status string, page uint64, size uint64, q string, sortColumn string, sortDirection string) ([]PromoCode, PromoCodeTotal, error)
	FindByIdPromocode(uid uint) (PromoCode, error)
	FindByPromoCode(promocode string) (PromoCode, error)
	UpdatePromocode(data PromoCode) (PromoCode, error)
	DeletePromocode(pid uint) (int64, error)

	CreateDeduction(data Deduction) (Deduction, error)
	FindByIdDeduction(uid uint) (Deduction, error)
	FindByCountryDeduction(country string) (Deduction, error)
	FilterDeduction(page, size uint64, q, sortColumn, sortDirection string) ([]Deduction, int64, error)
	UpdateDeduction(data Deduction) (Deduction, error)
	DeleteDeduction(pid uint) (int64, error)

	CreateInvoiceItems(data InvoiceItems) (InvoiceItems, error)
	FindAllInvoiceItems() ([]InvoiceItems, error)
	FindByIdInvoiceItems(uid uint) (InvoiceItems, error)
	UpdateInvoiceItems(data InvoiceItems) (InvoiceItems, error)
	DeleteInvoiceItems(pid uint) (int64, error)
	FindByInvoiceIdInvoiceItems(pid, uid uint) ([]InvoiceItems, error)

	CreateThreshold(data PaymentThreshold) (PaymentThreshold, error)
	FindAllThreshold() ([]PaymentThreshold, error)
	FindByIdThreshold(uid uint) (PaymentThreshold, error)
	FindByUserIDThreshold(uid uint) (PaymentThreshold, error)
	UpdateThreshold(data PaymentThreshold) (PaymentThreshold, error)
	UpdateAllThreshold() error
	DeleteThreshold(pid uint) (int64, error)

	CreatePaymentHistory(data PaymentHistory) (PaymentHistory, error)
	FindPaymentHistoryByIIDAndUID(iid uint, uid uint) (PaymentHistory, error)
	FindByUserIDPaymentHistory(uid uint, size, page uint64) ([]PaymentHistory, int64, error)
	FindPaymentHistory(uid uint) (PaymentHistory, error)
	FindByPromoIDPaymentHistory(pid uint, uid uint) (PaymentHistory, error)
	FindByDatePaymentHistory(createdDate string, uid uint) (PaymentHistory, error)
	FilterPaymentHistory(userID, page, size uint64, startdate, enddate, q, sortColumn, sortDirection string) ([]PaymentHistory, PaymentHistoryTotal, error)
	GetUserBalance(uid uint) float64
	FindAllEnvironment(userID uint) ([]Environment, error)
	FindAllByUser(userID uint, startDate, endDate time.Time) ([]Project, error)
	FindSubscription(pid uint) (Subscription, error)
	FindAllUser() ([]User, error)
	FindByUserOrganization(uid uint, startDate, endDate time.Time) ([]Organization, error)
	FindByIdOrganizationPlan(pid uint) (OrganizationPlan, error)

	CreateTransaction(data Transaction) (Transaction, error)
	FilterTransactionByStatus(userID, page, size uint64, status, startdate, enddate, q, sortColumn, sortDirection string) ([]Transaction, TransactionTotal, error)
	FindByIdTransaction(uid uint) (Transaction, error)
	FindByInvoiceIdTransaction(pid uint) (Transaction, error)
	UpdateTransaction(data Transaction) (Transaction, error)
	DeleteTransaction(pid uint) (int64, error)

	CreateGateway(data Gateway) (Gateway, error)
	FindAllGateway() ([]Gateway, error)
	FindActiveGateway() ([]Gateway, error)
	FindByIdGateway(uid uint) (Gateway, error)
	FindByCodeGateway(code string) (Gateway, error)
	UpdateGateway(data Gateway) (Gateway, error)
	DeleteGateway(pid uint) (int64, error)

	GetProjectUsageHistory(pid uint, startdate, enddate string) ([]UsageHistory, error)

	MigrateDB()
}
type DBStruct struct {
	db *gorm.DB
}

func NewDB(db *gorm.DB) Store {
	return &DBStruct{db}
}

func (d *DBStruct) MigrateDB() {
	d.db.AutoMigrate(
		Invoice{},
		InvoiceItems{},
		PaymentHistory{},
		Deduction{},
		PromoCode{},
		PaymentSetting{},
		PaymentThreshold{},
		Transaction{},
		Gateway{},
	)
}
