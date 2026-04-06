package controllers

import (
	"encoding/json"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"strconv"

	"io/ioutil"
	"net/http"

	"github.com/gorilla/mux"
)

// CreateDeduction godoc
// @Summary Create a new Deduction
// @Description Create a new Deduction with the input payload
// @Tags Deduction
// @Accept  json
// @Produce  json
// @Param body body doc.Deduction true "Create Deduction"
// @Success 201 {object} doc.Deduction
// @Router /payment/deduction [post]
func (server *Server) CreateDeduction(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data := models.Deduction{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	/*data.Prepare()
	err = data.Validate()
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}*/
	dataCreated, err := server.DB.CreateDeduction(data)
	if err != nil {
		//formattedError := formaterror.FormatError(err.Error())
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataCreated)
		return
	}
	deductionResponse, err := CreateDeductionResponse(&dataCreated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    deductionResponse,
		Success: 1,
		Message: "Success",
	})
}

// GetDeduction godoc
// @Summary Get Deduction
// @Description Get list of deductions
// @Tags Deductions
// @Accept  json
// @Produce  json
// @Success 200 {array} doc.Deduction
// @Router /payment/deduction [get]

func (server *Server) GetFilterDeduction(w http.ResponseWriter, r *http.Request) {
	size, _ := strconv.ParseUint(r.URL.Query().Get("size"), 10, 32)
	page, _ := strconv.ParseUint(r.URL.Query().Get("page"), 10, 32)
	search := r.URL.Query().Get("search")
	sortColumn := r.URL.Query().Get("sort-column")
	sortDirection := r.URL.Query().Get("sort-direction")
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
	datas, count, err := server.DB.FilterDeduction(page, size, search, sortColumn, sortDirection)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	responses.JSON(w, http.StatusOK, &map[string]interface{}{
		"count": count,
		"data":  datas,
	})
}

// GetDeductionById godoc
// @Summary Get Deduction by id
// @Description Get Deduction by id
// @Tags Deduction
// @Accept  json
// @Produce  json
// @Param id path int true "Deduction id"
// @Success 200 {object} doc.Deduction
// @Router /payment/deduction/{id} [get]
func (server *Server) GetDeductionById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataReceived, err := server.DB.FindByIdDeduction(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataReceived)
		return
	}
	deductionResponse, err := CreateDeductionResponse(&dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    deductionResponse,
		Success: 1,
		Message: "Success",
	})
}

// UpdateDeduction godoc
// @Summary Update a Deduction
// @Description Update a Deduction with the input payload
// @Tags Deduction
// @Accept  json
// @Produce  json
// @Param id path int true "Deduction id"
// @Param body body doc.Deduction true "Update Deduction"
// @Success 200 {object} doc.Deduction
// @Router /payment/deduction/{id} [put]
func (server *Server) UpdateDeduction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	dataReceived, err := server.DB.FindByIdDeduction(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	d := models.Deduction{}
	err = json.Unmarshal(body, &d)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}

	// dataReceived.Name = d.Name
	// dataReceived.Value = d.Value
	// dataReceived.IsPercent = d.IsPercent
	// dataReceived.Country = d.Country
	// dataReceived.Attributes = d.Attributes
	// dataReceived.Description = d.Description
	// dataReceived.EffectiveDate = d.EffectiveDate
	// dataReceived.UpdatedAt = time.Now()
	dataCreated, err := server.DB.UpdateDeduction(dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataCreated)
		return
	}
	deductionResponse, err := CreateDeductionResponse(&dataCreated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    deductionResponse,
		Success: 1,
		Message: "Success",
	})
}

//vars := mux.Vars(r)
//pid, err := strconv.ParseUint(vars["id"], 10, 64)
//if err != nil {
//responses.ERROR(w, http.StatusNotFound, err)
//return
//}
//data := models.PaymentSetting{}
//dataReceived, err := data.Find(server.DB, pid)
//if err != nil {
//responses.ERROR(w, http.StatusNotFound, err)
//return
//}
//decoder := json.NewDecoder(r.Body)
//if err := decoder.Decode(&data); err != nil {
//responses.ERROR(w, http.StatusBadRequest, err)
//return
//}
//defer r.Body.Close()
//dataCreated, err := dataReceived.Update(server.DB)
//if err != nil {
//responses.ERROR(w, http.StatusInternalServerError, err)
//return
//}
//responses.JSON(w, http.StatusCreated, dataCreated)

// DeleteDeduction godoc
// @Summary Delete a Deduction
// @Description Delete a Deduction with the input payload
// @Tags Deduction
// @Accept  json
// @Produce  json
// @Param id path int true "Deduction id"
// @Success 204 {object} doc.Deduction
// @Router /payment/deduction/{id} [delete]
func (server *Server) DeleteDeduction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	_, err = server.DB.DeleteDeduction(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusNoContent, "deleted success")
		return
	}
	responses.JSON(w, http.StatusNoContent, models.Response{
		Success: 1,
		Message: "Success",
	})
}

func CreateDeductionResponse(deduction *models.Deduction) (*doc.Deduction, error) {
	deductionResponse := doc.Deduction{}
	deductionBytes, _ := json.Marshal(deduction)
	err := json.Unmarshal(deductionBytes, &deductionResponse)
	if err != nil {
		return nil, err
	}
	return &deductionResponse, nil
}
