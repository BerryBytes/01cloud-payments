package models

type PayUPaymentRequest struct {
	Amount           string `json:"amount"`
	Txnid            string `json:"txnid"`
	Key              string `json:"key"`
	ProductInfo      string `json:"productinfo"`
	FirstName        string `json:"firstname"`
	Email            string `json:"email"`
	Hash             string `json:"hash"`
	Surl             string `json:"surl"`
	Phone            string `json:"phone"`
	ServiceProvider  string `json:"service_provider"`
	Furl             string `json:"furl"`
	TransactionID    string `json:"udf1"`
	EnforcePaymethod string `json:"enforce_paymethod"`
}

type PayUPaymentResponse struct {
	Amount           string `json:"amount"`
	Txnid            string `json:"txnid"`
	Key              string `json:"key"`
	ProductInfo      string `json:"productinfo"`
	FirstName        string `json:"firstname"`
	Email            string `json:"email"`
	Hash             string `json:"hash"`
	Surl             string `json:"surl"`
	Phone            string `json:"phone"`
	ServiceProvider  string `json:"service_provider"`
	Furl             string `json:"furl"`
	TransactionID    string `json:"udf1"`
	EnforcePaymethod string `json:"enforce_paymethod"`
	RefrenceID       string `gorm:"not null" json:"mihpayid"`
	PaymentMode      string `gorm:"not null" json:"mode"`
	Status           string `json:"status"`
}
