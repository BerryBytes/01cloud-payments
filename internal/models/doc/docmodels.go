package doc

import (
	"time"
)

type PaymentHistory struct {
	ID            uint         `json:"id,omitempty"`
	CreatedAt     time.Time    `json:"createdat,omitempty"`
	Title         string       `json:"title"`
	Remarks       string       `json:"remarks"`
	User          *User        `json:"user"`
	UserID        uint         `json:"user_id"`
	Debit         float64      `json:"debit"`  //Invoice
	Credit        float64      `json:"credit"` //payment
	Balance       float64      `json:"balance"`
	Invoice       *Invoice     `json:"invoice"`
	InvoiceID     uint         `json:"invoice_id"`
	Transaction   *Transaction `json:"transaction"`
	TransactionID uint         `json:"transaction_id"`
	PromoID       uint         `json:"promo_id"`
	Date          time.Time    `json:"date"`
}

type Transaction struct {
	ID          uint      `json:"id,omitempty"`
	CreatedAt   time.Time `json:"createdat,omitempty"`
	Title       string    `json:"title"`
	User        *User     `json:"user"`
	UserID      uint      `json:"user_id"`
	Amount      float64   `json:"amount"`
	Invoice     *Invoice  `json:"invoice"`
	InvoiceID   uint      `json:"invoice_id"`
	Gateway     *Gateway  `json:"gateway"`
	GatewayID   uint      `json:"gateway_id"`
	RefrenceID  string    `json:"ref_id"`
	PaymentMode string    `json:"mode"`
	PayLoad     string    `json:"pay_load"`
	Status      string    `json:"status"`
}

type Gateway struct {
	ID          uint        `json:"id,omitempty"`
	CreatedAt   time.Time   `json:"createdat,omitempty"`
	Name        string      `json:"name"`
	Code        string      `json:"code" `
	Icon        string      `json:"icon" `
	Description string      `json:"description" `
	Country     string      `json:"country" `
	InitUrl     string      `json:"init_url"`
	PaymentUrl  string      `json:"payment_url"`
	SuccessUrl  string      `json:"success_url"`
	FailureUrl  string      `json:"failure_url"`
	Active      bool        `json:"active"`
	Key         interface{} `json:"key"`
}

type Threshold struct {
	ID             uint      `json:"id,omitempty"`
	CreatedAt      time.Time `json:"createdat,omitempty"`
	User           uint      `json:"user"`
	UserID         uint      `json:"user_id"`
	ThresholdLimit uint      `json:"threshold_limit"`
	Email          string    `json:"email"`
	Active         bool      `json:"active"`
	MessageSent    bool      `json:"message_sent"`
}

type Deduction struct {
	ID            uint      `json:"id,omitempty"`
	CreatedAt     time.Time `json:"createdat,omitempty"`
	Name          string    `json:"name"`
	Value         uint      `json:"value"`
	IsPercent     bool      `json:"is_percent"`
	Country       string    `json:"country"`
	Description   string    `json:"description"`
	Attributes    string    `json:"attributes"`
	EffectiveDate time.Time `json:"date"`
}

type PromoCode struct {
	ID         uint      `json:"id,omitempty"`
	CreatedAt  time.Time `json:"createdat,omitempty"`
	Title      string    `json:"title"`
	Code       string    `json:"code"`
	IsPercent  bool      `json:"is_percent"`
	Discount   uint      `json:"discount"`
	ExpiryDate string    `json:"expiry_date"`
	Limit      uint      `json:"limit"`
	Count      uint      `json:"count"`
	Active     bool      `json:"active"`
}

type InvoiceItems struct {
	ID         uint      `json:"id,omitempty"`
	CreatedAt  time.Time `json:"createdat,omitempty"`
	Invoice    *Invoice  `json:"invoice"`
	InvoiceID  uint      `json:"invoice_id"`
	User       *User     `json:"user"`
	UserID     uint      `json:"user_id"`
	Particular string    `json:"particular"`
	Rate       float64   `json:"rate"`
	Days       uint      `json:"days"`
	Total      float64   `json:"total"`
}

type PaymentSetting struct {
	ID                uint      `json:"id,omitempty"`
	CreatedAt         time.Time `json:"createdat,omitempty"`
	User              *User     `json:"user"`
	UserID            uint      `json:"user_id"`
	Country           string    `json:"country"`
	State             string    `json:"state"`
	City              string    `json:"city"`
	Street            string    `json:"street"`
	PostalCode        string    `json:"postal_code"`
	Promocode         string    `json:"promocode"`
	Discount          float64   `json:"discount"`
	DiscountIsPercent bool      `json:"discount_is_percent"`
	EnableDiscount    *bool     `json:"enable_discount"`
}

type User struct {
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	Email         string `json:"email,omitempty"`
	Image         string `json:"image,omitempty"`
	Company       string `json:"company,omitempty"`
	Designation   string `json:"designation,omitempty"`
	Password      string `json:"password,omitempty"`
	EmailVerified bool   `json:"email_verified"`
	Active        bool   `json:"active"`
	IsAdmin       bool   `json:"is_admin,omitempty"`
}

type Invoice struct {
	ID           uint           `json:"id,omitempty"`
	CreatedAt    time.Time      `json:"createdat,omitempty"`
	Title        string         `json:"title"`
	Remarks      string         `json:"remarks"`
	User         *User          `json:"user"`
	UserID       uint           `json:"user_id"`
	StartDate    time.Time      `json:"start_date"`
	EndDate      time.Time      `json:"end_date"`
	SubTotal     float64        `json:"sub_total"`
	PromoAmount  float64        `json:"promo_amount"`
	DeductAmount float64        `json:"deduct_amount"`
	TotalCost    float64        `json:"total_cost"`
	PromoCode    *PromoCode     `json:"promocode"`
	PromoCodeID  uint           `json:"promo_code_id"`
	Deduction    *Deduction     `json:"deduction"`
	DeductionID  uint           `json:"deduction_id"`
	IsPaid       bool           `json:"is_paid"`
	InvoiceItems []InvoiceItems `json:"invoice_items"`
}
type PaymentThreshold struct {
	ID             uint      `json:"id,omitempty"`
	CreatedAt      time.Time `json:"createdat,omitempty"`
	User           uint      `json:"user"`
	UserID         uint      `json:"user_id"`
	ThresholdLimit uint      `json:"threshold_limit"`
	Email          string    `json:"email"`
	Active         bool      `json:"active"`
	MessageSent    bool      `json:"message_sent"`
}

var FormData map[string]interface{}
