package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
)

// func (server *Server) CreateTransaction(w http.ResponseWriter, r *http.Request) {
// 	body, err := ioutil.ReadAll(r.Body)
// 	if err != nil {
// 		responses.ERROR(w, http.StatusUnprocessableEntity, err)
// 		return
// 	}
// 	data := models.Transaction{}
// 	err = json.Unmarshal(body, &data)
// 	if err != nil {
// 		responses.ERROR(w, http.StatusUnprocessableEntity, err)
// 		return
// 	}
// 	/*data.Prepare()
// 	err = data.Validate()
// 	if err != nil {
// 		responses.ERROR(w, http.StatusUnprocessableEntity, err)
// 		return
// 	}*/
// 	dataCreated, err := server.DB.CreateTransaction(data)
// 	if err != nil {
// 		//formattedError := formaterror.FormatError(err.Error())
// 		responses.ERROR(w, http.StatusInternalServerError, err)
// 		return
// 	}
// 	responses.JSON(w, http.StatusCreated, dataCreated)
// }

// GetTransactions godoc
// @Summary Transactions of 01cloud for admin
// @Description Transactions of 01cloud for admin
// @Tags Transaction
// @Accept  json
// @Produce  json
// @Param x-user-role header string true "x-user-role"
// @Param status path string true "Status"
// @Param user_id path string true "User ID"
// @Param startdate path string true "Start Date"
// @Param enddate path string true "End Date"
// @Param size path string true "Size"
// @Param page path string true "Page"
// @Param search path string true "Search"
// @Param sort-column path string true "Sort-Column"
// @Param sort-Direction path string true "Sort-Direction"
// @Success 200 {object} doc.Transaction
// @Router  /payment/transaction [get]
func (server *Server) GetTransaction(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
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
	datas, totalTransaction, err := server.DB.FilterTransactionByStatus(userID, page, size, status, startdate, enddate, search, sortColumn, sortDirection)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, &map[string]interface{}{
			"count": totalTransaction.Count,
			"data":  datas,
		})
	}
	transactionDatas := []doc.Transaction{}
	for _, data := range datas {
		transaction, err := CreateTransactionResponse(&data)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		transactionDatas = append(transactionDatas, *transaction)
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    transactionDatas,
		Count:   totalTransaction.Count,
		Success: 1,
		Message: "Success",
		Total:   totalTransaction,
	})
}

func CreateTransactionResponse(transaction *models.Transaction) (*doc.Transaction, error) {
	transactionResponse := doc.Transaction{}
	deductionBytes, _ := json.Marshal(transaction)
	err := json.Unmarshal(deductionBytes, &transactionResponse)
	if err != nil {
		return nil, err
	}
	return &transactionResponse, nil
}

// func (server *Server) GetTransactionById(w http.ResponseWriter, r *http.Request) {
// 	vars := mux.Vars(r)
// 	pid, err := strconv.ParseUint(vars["id"], 10, 64)
// 	if err != nil {
// 		responses.ERROR(w, http.StatusUnprocessableEntity, err)
// 		return
// 	}
// 	dataReceived, err := server.DB.FindByIdTransaction(uint(pid))
// 	if err != nil {
// 		responses.ERROR(w, http.StatusNotFound, err)
// 		return
// 	}
// 	responses.JSON(w, http.StatusOK, dataReceived)
// }
