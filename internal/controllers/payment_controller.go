package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
)

// PayNowRequest godoc
// @Summary Get Payment Details
// @Description Get Payment Details
// @Tags Payment
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Param code path string true "gateway code"
// @Success 200 {object} map[string]interface{}
// @Router /payment/init/{code} [get]
func (server *Server) PayNowRequest(w http.ResponseWriter, r *http.Request) {
	// check status of that invoice
	// if paid, dont do anything, return
	// if no invoice, create a invoice and save on transaction_history as credit - done automatically
	// create new transaction, set status pending
	// return all required form data for payu
	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	user, err := server.DB.FindUserByID(uint(userID))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	vars := mux.Vars(r)
	code := vars["code"]
	gateway, err := server.DB.FindByCodeGateway(code)
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	amount := r.URL.Query().Get("amount")
	if amount == "" {
		responses.ERROR(w, http.StatusUnprocessableEntity, errors.New("amount is required"))
		return
	}
	totalAmount, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	transactionData, err := server.DB.CreateTransaction(models.Transaction{
		Title:     fmt.Sprintf("Payment of amount $%.2f via %s", totalAmount, code),
		UserID:    uint(userID),
		User:      &user,
		Amount:    totalAmount,
		GatewayID: gateway.ID,
		Gateway:   &gateway,
		Status:    "pending",
	})
	if err != nil {
		log.Error(err)
	}
	service := newPaymentGateway(gateway)
	form, err := service.GetForm(transactionData)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, form)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    form,
		Success: 1,
		Message: "Success",
	})
}

func (server *Server) PaymentSuccess(w http.ResponseWriter, r *http.Request) {
	// parse transaction
	// confirm if paid
	// update transaction status to paid
	// add transaction_history as debit
	// update invoice as paid
	log.Infof("Success payment referer :: %s , payload :: %s", r.Referer(), r.Form.Encode())
	vars := mux.Vars(r)
	code := vars["code"]
	gateway, err := server.DB.FindByCodeGateway(code)
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	service := newPaymentGateway(gateway)
	gatewayResponse, err := service.ParseSuccess(r)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	transaction, err := server.DB.FindByIdTransaction(uint(gatewayResponse.TransID))
	if err != nil {
		responses.JSON(w, http.StatusNotFound, "Invalid transaction")
		return
	}
	transaction.Status = "success"
	transaction.PaymentMode = gatewayResponse.PaymentMode
	transaction.RefrenceID = gatewayResponse.RefID
	transaction.PayLoad = gatewayResponse.PayLoad
	_, err = server.DB.UpdateTransaction(transaction)
	if err != nil {
		log.Print(err)
	}
	start := getDefaultStartDate(server.DB, uint(transaction.UserID), time.Now())
	end := getDefaultEndDate()
	invoice, err := calculateInvoice(server.DB, uint(transaction.UserID), start, end, "")
	if err == nil && (server.DB.GetUserBalance(transaction.UserID)+transaction.Amount)-invoice.TotalCost >= -0.5 && invoice.TotalCost != 0 {
		inv, err := server.DB.CreateInvoice(*invoice)
		if err == nil {
			paymentHistory := models.PaymentHistory{}
			paymentHistory.Title = fmt.Sprintf("Invoice for %s %d-%d", end.Month().String(), start.Day(), end.Day())
			paymentHistory.Credit = 0
			paymentHistory.Debit = invoice.TotalCost
			paymentHistory.Balance = server.DB.GetUserBalance(transaction.UserID) - invoice.TotalCost
			paymentHistory.InvoiceID = inv.ID
			paymentHistory.UserID = inv.UserID
			paymentHistory.Date = time.Now()
			_, _ = server.DB.CreatePaymentHistory(paymentHistory)
			if err != nil {
				log.Error(err)

			}
		}
	}
	paymentHistory := models.PaymentHistory{}
	paymentHistory.Title = transaction.Title
	paymentHistory.Debit = 0
	paymentHistory.Credit = transaction.Amount
	paymentHistory.Balance = server.DB.GetUserBalance(transaction.UserID) + transaction.Amount
	paymentHistory.TransactionID = transaction.ID
	paymentHistory.UserID = transaction.UserID
	paymentHistory.Date = time.Now()
	_, err = server.DB.CreatePaymentHistory(paymentHistory)
	if err != nil {
		log.Error(err)
	}
	//responses.JSON(w, http.StatusOK, response)
	uiUrl := os.Getenv("PAYMENT_SUCCESS_UI_URL")
	if uiUrl == "" {
		uiUrl = "http://localhost:3000/payment/success"
	}
	log.Printf("Success payment again referer :: %s , payload :: %s", r.Referer(), r.Form.Encode())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(fmt.Sprintf("<meta http-equiv='refresh' content='0;url=%s'/>", uiUrl)))
}

func (server *Server) PaymentFailure(w http.ResponseWriter, r *http.Request) {
	log.Printf("Failed payment referer :: %s , payload :: %s", r.Referer(), r.Form.Encode())
	vars := mux.Vars(r)
	code := vars["code"]
	gateway, err := server.DB.FindByCodeGateway(code)
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	service := newPaymentGateway(gateway)
	gatewayResponse, err := service.ParseFailure(r)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	transaction := models.Transaction{}
	transaction.Status = "failed"
	transaction.ID = uint(gatewayResponse.TransID)
	transaction.PayLoad = gatewayResponse.PayLoad
	_, err = server.DB.UpdateTransaction(transaction)
	if err != nil {
		log.Print(err)
	}
	uiUrl := os.Getenv("PAYMENT_FAILED_UI_URL")
	if uiUrl == "" {
		uiUrl = "http://localhost:3000/payment/failure"
	}
	log.Printf("Failed payment again referer :: %s , payload :: %s", r.Referer(), r.Form.Encode())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(fmt.Sprintf("<meta http-equiv='refresh' content='0;url=%s'/>", uiUrl)))
}

// // Exchange rate
type ExchangeRate struct {
	Success   bool   `json:"success"`
	Timestamp int64  `json:"timestamp"`
	Base      string `json:"base"`
	Date      string `json:"date"`
	Rates     struct {
		Usd float64 `json:"USD"`
		Inr float64 `json:"INR"`
		Npr float64 `json:"NPR"`
	} `json:"rates"`
}

var exchangeRate ExchangeRate

func (server *Server) GetRate(w http.ResponseWriter, r *http.Request) {
	responses.JSON(w, http.StatusOK, GetExchangeRate(false))
}

func (server *Server) UpdateRate(w http.ResponseWriter, r *http.Request) {
	responses.JSON(w, http.StatusOK, GetExchangeRate(true))
}

func GetExchangeRate(force bool) ExchangeRate {
	if !force && exchangeRate.Timestamp+60*60*24 > time.Now().Unix() {
		return exchangeRate
	}
	apiKey := os.Getenv("EXCHANGE_RATES_API_KEY")
	if apiKey == "" {
		log.Warn("EXCHANGE_RATES_API_KEY is not set; using fallback currency rates")
		exchangeRate.Rates.Usd = 1
		exchangeRate.Rates.Inr = 75
		exchangeRate.Rates.Npr = 120
		return exchangeRate
	}
	url := fmt.Sprintf("http://api.exchangeratesapi.io/v1/latest?access_key=%s&symbols=USD,INR,NPR", apiKey)
	var err error
	if resp, err := http.Get(url); err == nil {
		if body, err := ioutil.ReadAll(resp.Body); err == nil {
			if err = json.Unmarshal(body, &exchangeRate); err == nil {
				return exchangeRate
			}
		}
	}
	log.Printf("Rate fetch error :: %v", err)
	exchangeRate.Rates.Usd = 1
	exchangeRate.Rates.Inr = 75
	return exchangeRate
}

func newPaymentGateway(gateway models.Gateway) models.GatewayInterface {
	switch gateway.Code {
	case "payu":
		return util.NewPayUGateway(gateway)
	case "paypal":
		return util.NewPayPalGateway(gateway)
	case "stripe":
		return util.NewStripeGateway(gateway)
	default:
		return nil
	}
}
