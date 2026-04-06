package controllers

import (
	"encoding/json"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"strconv"

	"net/http"
)

// GetPaymentHistory godoc
// @Summary Get PaymentHistory
// @Description Get list of PaymentHistory
// @Tags PaymentHistory
// @Accept  json
// @Produce  json
// @Param x-user-id header integer true "x-user-id"
// @Success 200 {array} doc.PaymentHistory
// @Router /payment/paymenthistory [get]
func (server *Server) GetPaymentHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	size, _ := strconv.ParseUint(r.URL.Query().Get("size"), 10, 32)
	page, _ := strconv.ParseUint(r.URL.Query().Get("page"), 10, 32)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	datas, count, _ := server.DB.FindByUserIDPaymentHistory(uint(userID), size, page)
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, &map[string]interface{}{
			"count": count,
			"data":  datas,
		})
	}
	paymenthistoryDatas := []doc.PaymentHistory{}
	for _, data := range datas {
		paymenthistory, err := CreatePaymentHistoryResponse(&data)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		paymenthistoryDatas = append(paymenthistoryDatas, *paymenthistory)
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    paymenthistoryDatas,
		Count:   int(count),
		Success: 1,
		Message: "Success",
	})
}

func (server *Server) GetPaymentHistories(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.ParseUint(r.URL.Query().Get("user_id"), 10, 32)
	size, _ := strconv.ParseUint(r.URL.Query().Get("size"), 10, 32)
	page, _ := strconv.ParseUint(r.URL.Query().Get("page"), 10, 32)
	search := r.URL.Query().Get("search")
	sortColumn := r.URL.Query().Get("sort-column")
	sortDirection := r.URL.Query().Get("sort-direction")
	startdate := r.URL.Query().Get("startdate")
	enddate := r.URL.Query().Get("endate")
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if sortColumn == "" {
		sortColumn = "id"
	}
	if sortDirection == "" {
		sortDirection = "desc"
	}
	datas, totalPayment, err := server.DB.FilterPaymentHistory(userID, page, size, startdate, enddate, search, sortColumn, sortDirection)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, &map[string]interface{}{
			"count": totalPayment.Count,
			"data":  datas,
		})
	}
	paymenthistoryDatas := []doc.PaymentHistory{}
	for _, data := range datas {
		paymenthistory, err := CreatePaymentHistoryResponse(&data)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		paymenthistoryDatas = append(paymenthistoryDatas, *paymenthistory)
	}

	responses.JSON(w, http.StatusOK, models.Response{
		Data:    paymenthistoryDatas,
		Count:   totalPayment.Count,
		Success: 1,
		Message: "Success",
		Total:   totalPayment,
	})
}

func CreatePaymentHistoryResponse(paymenthistory *models.PaymentHistory) (*doc.PaymentHistory, error) {
	paymenthistoryResponse := doc.PaymentHistory{}
	deductionBytes, _ := json.Marshal(paymenthistory)
	err := json.Unmarshal(deductionBytes, &paymenthistoryResponse)
	if err != nil {
		return nil, err
	}
	return &paymenthistoryResponse, nil
}
