package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"io/ioutil"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// CreatePaymentSetting godoc
// @Summary Create a new PaymentSetting
// @Description Create a new PaymentSetting with the input paylod
// @Tags PaymentSetting
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Param body body doc.PaymentSetting true "Create PaymentSetting"
// @Success 201 {object} doc.PaymentSetting
// @Router /payment/paymentsetting [post]
func (server *Server) CreatePaymentSetting(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data := models.PaymentSetting{}
	datapayment, err := server.DB.FindByUserIDPaymentSetting(uint(userID))
	if err == nil {
		data = datapayment
	}
	err = json.Unmarshal(body, &data)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if err = data.Validate(); err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if data.Promocode != "" && data.Promocode != "NA" {
		promo, err := server.DB.FindByPromoCode(data.Promocode)
		if err != nil {
			responses.ERROR(w, http.StatusNotFound, errors.New("invalid promocode"))
			return
		}
		_, err = server.DB.FindByPromoIDPaymentHistory(promo.ID, uint(userID))
		if err == nil {
			responses.ERROR(w, http.StatusNotFound, errors.New("promocode code already applied"))
			return
		}
		if !promo.IsPercent && promo.Discount > 0 {
			err = UpdatePromoCount(server.DB, promo)
			if err != nil {
				responses.ERROR(w, http.StatusBadRequest, err)
				return
			}
			//Add to payment history balance
			paymentHistory := models.PaymentHistory{}
			paymentHistory.Title = fmt.Sprintf("Applied coupon '%s' of amount $%d ", promo.Title, promo.Discount)
			paymentHistory.Credit = float64(promo.Discount)
			paymentHistory.Debit = 0
			paymentHistory.Balance = server.DB.GetUserBalance(uint(userID)) + float64(promo.Discount)
			paymentHistory.InvoiceID = 0
			paymentHistory.UserID = uint(userID)
			paymentHistory.PromoID = promo.ID
			paymentHistory.Date = time.Now()
			_, err = server.DB.CreatePaymentHistory(paymentHistory)
			if err != nil {
				responses.ERROR(w, http.StatusBadRequest, err)
				return
			}
			ps, _ := CreatePaymentSettingResponse(&datapayment)
			responses.JSON(w, http.StatusCreated, models.Response{
				Data:    ps,
				Success: 1,
				Message: "Success",
			})
			return
		}
	}
	data.UserID = uint(userID)
	dataCreated, err := server.DB.CreatePaymentSetting(data)
	if err != nil {
		//formattedError := formaterror.FormatError(err.Error())
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataCreated)
		return
	}
	paymentsettingResponse, err := CreatePaymentSettingResponse(&dataCreated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    paymentsettingResponse,
		Success: 1,
		Message: "Success",
	})
}

/*func (server *Server) SavePromoCode(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data := models.PaymentSetting{}

	err = json.Unmarshal(body, &data)

	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataPromo := models.PromoCode{}
	dataCreated, err := dataPromo.FindByPromoCode(server.DB, data.Promocode)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	responses.JSON(w, http.StatusCreated, dataCreated)
}*/

// GetPaymentSetting godoc
// @Summary Get PaymentSetting
// @Description Get list of PaymentSetting
// @Tags PaymentSetting
// @Param x-user-id header integer true "x-user-id"
// @Accept  json
// @Produce  json
// @Success 200 {array} doc.PaymentSetting
// @Router /payment/paymentsetting [get]
func (server *Server) GetPaymentSetting(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		return
	}
	datas, _ := server.DB.FindByUserIDPaymentSetting(uint(userID))
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, datas)
		return
	}
	paymentsettingResponse, err := CreatePaymentSettingResponse(&datas)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    paymentsettingResponse,
		Success: 1,
		Message: "Success",
	})
}

// GetPaymentSettingById godoc
// @Summary Get PaymentSetting by id
// @Description Get PaymentSetting by id
// @Tags PaymentSetting
// @Accept  json
// @Produce  json
// @Param id path int true "PaymentSetting id"
// @Success 200 {object} doc.PaymentSetting
// @Router /payment/paymentsetting/{id} [get]
func (server *Server) GetPaymentSettingById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusBadRequest, err)
		return
	}
	dataReceived, _ := server.DB.FindByUserIDPaymentSetting(uint(pid))
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataReceived)
		return
	}
	paymentsettingResponse, err := CreatePaymentSettingResponse(&dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    paymentsettingResponse,
		Success: 1,
		Message: "Success",
	})
}

// UpdatePaymentSetting godoc
// @Summary Update a PaymentSetting
// @Description Update a PaymentSetting with the input payload
// @Tags PaymentSetting
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Param id path int true "PaymentSetting id"
// @Param body body doc.PaymentSetting true "Update PaymentSetting"
// @Success 200 {object} doc.PaymentSetting
// @Router /payment/paymentsetting/{id} [put]
func (server *Server) UpdatePaymentSetting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data, _ := server.DB.FindByUserIDPaymentSetting(uint(pid))
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	err = json.Unmarshal(body, &data)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if err = data.Validate(); err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataCreated, err := server.DB.CreatePaymentSetting(data)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataCreated)
		return
	}
	paymentsettingResponse, err := CreatePaymentSettingResponse(&dataCreated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    paymentsettingResponse,
		Success: 1,
		Message: "Success",
	})
}

// DeletePaymentSetting godoc
// @Summary Delete a PaymentSetting
// @Description Delete a PaymentSetting with the input payload
// @Tags PaymentSetting
// @Accept  json
// @Produce  json
// @Param id path int true "PaymentSetting id"
// @Success 204 {object} doc.PaymentSetting
// @Router /payment/paymentsetting/{id} [delete]
func (server *Server) DeletePaymentSetting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	aid := vars["id"]
	id, _ := strconv.ParseUint(aid, 10, 64)
	_, err := server.DB.DeletePaymentSetting(uint(id))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusNoContent, nil)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Success: 1,
		Message: "Success",
	})
}

func UpdatePromoCount(db models.Store, promo models.PromoCode) error {
	p, err := db.FindByPromoCode(promo.Code)
	if err != nil {
		return err
	}
	p.Count += 1
	_, err = db.UpdatePromocode(p)
	if err != nil {
		return err
	}
	return nil
}

func CreatePaymentSettingResponse(paymentsetting *models.PaymentSetting) (*doc.PaymentSetting, error) {
	paymentsettingResponse := doc.PaymentSetting{}
	paymentsettingBytes, _ := json.Marshal(paymentsetting)
	err := json.Unmarshal(paymentsettingBytes, &paymentsettingResponse)
	if err != nil {
		return nil, err
	}
	return &paymentsettingResponse, nil
}
