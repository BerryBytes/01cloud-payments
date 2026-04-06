package controllers

import (
	"bytes"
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

	"github.com/sirupsen/logrus"
)

func (server *Server) CreateInvoiceHistory(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("uid")
	if id == "" {
		responses.ERROR(w, http.StatusNotFound, errors.New("must provide uid parameter"))
		return
	}
	var datestart time.Time
	var dateend time.Time
	month := r.URL.Query().Get("month")
	if month != "" {
		monthget, err := time.Parse("2006-01", month)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		datestart = time.Date(monthget.Year(), monthget.Month(), 1, 0, 0, 0, 0, time.UTC)
		dateend = time.Date(monthget.Year(), monthget.Month()+1, 1, 0, 0, -1, 0, time.UTC)

	} else {
		t := time.Now()
		datestart = time.Date(t.Year(), t.Month()-1, 1, 0, 0, 0, 0, time.UTC)
		dateend = time.Date(t.Year(), t.Month(), 1, 0, 0, -1, 0, time.UTC)
	}

	title := fmt.Sprintf("Invoice for %s", dateend.Month().String())
	usersList := []models.User{}
	if id == "0" {
		users, err := server.DB.FindAllUser()
		if err != nil {
			responses.ERROR(w, http.StatusNotFound, err)
			return
		}
		usersList = users
	} else {
		uid, err := strconv.ParseUint(id, 10, 64)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		user, err := server.DB.FindUserByID(uint(uid))
		if err != nil {
			responses.ERROR(w, http.StatusNotFound, err)
			return
		}
		usersList = append(usersList, user)

	}
	invoices := []models.Invoice{}
	for _, user := range usersList {
		_, err := server.DB.FindByDatePaymentHistory(dateend.Add(time.Second).Format("2006-01-02"), user.ID)
		if err == nil {
			logrus.Error("invoice already exist", err)
			continue
		}
		datestart = getDefaultStartDate(server.DB, uint(user.ID), datestart)
		invoice, err := calculateInvoice(server.DB, user.ID, datestart, dateend, title)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		paymentHistory := models.PaymentHistory{}
		paymentHistory.Title = title
		paymentHistory.Credit = 0
		paymentHistory.Debit = invoice.TotalCost
		paymentHistory.Balance = server.DB.GetUserBalance(user.ID) - invoice.TotalCost
		paymentHistory.InvoiceID = invoice.ID
		paymentHistory.UserID = invoice.UserID
		paymentHistory.Date = invoice.EndDate.Add(time.Second)
		_, err = server.DB.CreatePaymentHistory(paymentHistory)
		if err != nil {
			responses.ERROR(w, http.StatusInternalServerError, err)
			return
		}
		invoices = append(invoices, *invoice)
	}
	responses.JSON(w, http.StatusOK, invoices)
}

func (server *Server) CheckPayment(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("uid")
	if id == "" {
		responses.ERROR(w, http.StatusNotFound, errors.New("must provide uid parameter"))
		return
	}
	users := []models.User{}
	var err error
	if id == "0" {
		users, err = server.DB.FindAllUser()
		if err != nil {
			responses.ERROR(w, http.StatusNotFound, err)
			return
		}
	} else {
		uid, _ := strconv.ParseUint(id, 10, 64)
		user, err := server.DB.FindUserByID(uint(uid))
		if err != nil {
			responses.ERROR(w, http.StatusNotFound, err)
			return
		}
		users = append(users, user)
	}
	config, _ := ReadConfigFile()
	if config.PaymentThresholdDays == 0 {
		config.PaymentThresholdDays = 7
	}
	if config.DeleteThresholdDays == 0 {
		config.DeleteThresholdDays = 28
	}
	if len(config.MailSendingDays) == 0 {
		config.MailSendingDays = []int{1, 2, 3, 4, 5, 6, 7, 8, 14, 21, 22, 23, 24, 25, 26, 27, 28}
	}
	endDate := r.URL.Query().Get("date")
	t := time.Now().Round(time.Hour * 24)
	if endDate != "" {
		ti, err := time.Parse("2006-01-02", endDate)
		if err == nil {
			t = ti
		}
	}
	startDate := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	paymentThresholdDate := startDate.AddDate(0, 0, config.PaymentThresholdDays)
	deleteThresholdDate := startDate.AddDate(0, 0, config.DeleteThresholdDays)
	calenderDay := t.Sub(startDate).Hours() / 24
	for _, user := range users {
		err := server.CheckThresholdLimit(user)
		if err != nil {
			logrus.Error("error in threshold limit check ::", err)
		}
		if !util.SliceContains(config.MailSendingDays, int(calenderDay)) {
			continue
		}
		balance := server.DB.GetUserBalance(user.ID)
		paymentsettings, _ := server.DB.FindByUserIDPaymentSetting(user.ID)
		var appliedDiscount float64
		var promocodeData models.PromoCode
		if paymentsettings.Promocode != "" {
			promocodeData, _ = server.DB.FindByPromoCode(paymentsettings.Promocode)
			if promocodeData.IsPercent {
				appliedDiscount = float64(promocodeData.Discount) * balance / float64(100)
			}
		} else if util.GetBoolValue(paymentsettings.EnableDiscount) {
			if paymentsettings.DiscountIsPercent {
				appliedDiscount = float64(paymentsettings.Discount) * balance / float64(100)
			} else {
				appliedDiscount = paymentsettings.Discount
			}
		}
		if appliedDiscount > balance {
			appliedDiscount = balance
		}
		appliedTotal := balance - appliedDiscount
		if appliedTotal > -5 {
			continue
		}
		if t.After(startDate) && t.Before(paymentThresholdDate) {
			BeforePaymentThresholdDays(user, appliedTotal, t, paymentThresholdDate)
		}
		if t.Equal(paymentThresholdDate) {
			err := server.AtPaymentThresholdDay(user, appliedTotal, t, paymentThresholdDate)
			if err != nil {
				continue
			}
		}
		if t.After(paymentThresholdDate) && t.Before(deleteThresholdDate) {
			AfterPaymentThresholdDays(user, appliedTotal, t, deleteThresholdDate)
		}
		if t.Equal(deleteThresholdDate) {
			err := server.AtDeletePaymentThresholdDay(user, appliedTotal, t, deleteThresholdDate)
			if err != nil {
				continue
			}
		}
	}
}

type Config struct {
	PaymentThresholdDays int   `json:"payment_threshold_days"`
	DeleteThresholdDays  int   `json:"delete_threshold_days"`
	MailSendingDays      []int `json:"mail_sending_days"`
}

func ReadConfigFile() (*Config, error) {
	file, err := ioutil.ReadFile("/data/config.json")
	if err != nil {
		return nil, err
	}
	res := Config{}
	err = json.Unmarshal(file, &res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func BeforePaymentThresholdDays(user models.User, balance float64, date, threshold time.Time) {
	days := threshold.Sub(date).Hours()/24 + 1
	err := util.SendOutstandingPaymentEmail(user.Email, balance, days)
	if err != nil {
		logrus.Error(err)
	}
}

func (server *Server) AtPaymentThresholdDay(user models.User, balance float64, date, threshold time.Time) error {
	projects, err := server.DB.FindAllByUser(user.ID, date, threshold)
	if err != nil {
		logrus.Error(err)
		return err
	}
	data := []byte(`{"is_operational":false}`)
	for _, project := range projects {
		_, err := http.Post(fmt.Sprintf(os.Getenv("BASE_URL")+"/project/%d/deactivate?token=%s", project.ID, os.Getenv("API_SECRET")), "application/json", bytes.NewBuffer(data))
		if err != nil {
			logrus.Error(err)
		}
	}
	err = util.SendSuspendendEmail(user.Email, balance)
	if err != nil {
		logrus.Error(err)
	}
	return nil
}

func AfterPaymentThresholdDays(user models.User, balance float64, date, threshold time.Time) {
	days := threshold.Sub(date).Hours()/24 + 1
	err := util.SendTerminationReminderEmail(user.Email, balance, days)
	if err != nil {
		logrus.Error(err)
	}
}

func (server *Server) AtDeletePaymentThresholdDay(user models.User, balance float64, date, threshold time.Time) error {
	projects, err := server.DB.FindAllByUser(user.ID, date, threshold)
	if err != nil {
		logrus.Error(err)
		return err
	}
	for _, project := range projects {
		requestURL := fmt.Sprintf(os.Getenv("BASE_URL")+"/project/%d/all-resources?token=%s", project.ID, os.Getenv("API_SECRET"))
		request, err := http.NewRequest("DELETE", requestURL, nil)
		if err != nil {
			logrus.Error("error creating request:", err)
			return err
		}
		client := &http.Client{}
		resp, err := client.Do(request)
		if err != nil {
			logrus.Error("error sending request ::", err)
			return err
		}
		resp.Body.Close()
	}
	err = util.SendDeletionofAllResourceEmail(user.Email, balance)
	if err != nil {
		logrus.Error(err)
	}
	return nil
}

func (server *Server) CheckThresholdLimit(user models.User) error {
	threshold, err := server.DB.FindByUserIDThreshold(uint(user.ID))
	if err != nil {
		return err
	}
	if !threshold.Active {
		return errors.New("threshold limit not active")
	}
	datestart := getDefaultStartDate(server.DB, user.ID, time.Now())
	dateend := getDefaultEndDate()
	invoice, err := calculateInvoice(server.DB, uint(user.ID), datestart, dateend, "")
	if err != nil {
		return err
	}
	if invoice.TotalCost < float64(threshold.ThresholdLimit) && threshold.MessageSent {
		threshold.MessageSent = false
		_, err = server.DB.UpdateThreshold(threshold)
		if err != nil {
			logrus.Error(err)
		}
	}
	if !threshold.MessageSent {
		if threshold.ThresholdLimit < uint(invoice.TotalCost) {
			err := util.SendThresholdLimitExceedEmail(user.Email, invoice.TotalCost, threshold.ThresholdLimit)
			if err != nil {
				logrus.Error(err)
			}
			if err == nil {
				threshold.MessageSent = true
				_, err = server.DB.UpdateThreshold(threshold)
				if err != nil {
					logrus.Error(err)
				}
			}
		}
	}
	return nil
}
