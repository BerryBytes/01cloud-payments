package controllers

import (
	"encoding/json"
	"errors"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"strconv"

	"io/ioutil"
	"net/http"

	"github.com/gorilla/mux"
)

// CreatePromoCode godoc
// @Summary Create a new PromoCode
// @Description Create a new PromoCode with the input payload
// @Tags PromoCode
// @Accept  json
// @Produce  json
// @Param body body doc.PromoCode true "Create PromoCode"
// @Success 201 {object} doc.PromoCode
// @Router /payment/promocode [post]
func (server *Server) CreatePromoCode(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data := models.PromoCode{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data.Prepare()
	err = data.Validate()
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if server.DB.IsPromocodeExists(data.Code, 0) {
		responses.ERROR(w, http.StatusConflict, errors.New("code already exists"))
		return
	}
	promocode, err := server.DB.CreatePromocode(data)

	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, promocode)
		return
	}
	promocodeResponse, err := CreatePromocodeResponse(&promocode)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    promocodeResponse,
		Success: 1,
		Message: "Success",
	})
}

// GetPromocode godoc
// @Summary Promocode of 01cloud for admin
// @Description Promocode of 01cloud for admin
// @Tags Promocode
// @Accept  json
// @Produce  json
// @Param status path string true "Status"
// @Param user_id path string true "User ID"
// @Param size path string true "Size"
// @Param page path string true "Page"
// @Param search path string true "Search"
// @Param sort-column path string true "Sort-Column"
// @Param sort-Direction path string true "Sort-Direction"
// @Success 200 {object} doc.PromoCode
// @Router  /payment/promocode [get]
func (server *Server) GetPromoCode(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	page, _ := strconv.ParseUint(r.URL.Query().Get("page"), 10, 32)
	size, _ := strconv.ParseUint(r.URL.Query().Get("size"), 10, 32)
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
	datas, totalPromoCodePayement, err := server.DB.FindPromocodeFilterByStatus(status, page, size, search, sortColumn, sortDirection)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, &map[string]interface{}{
			"count": totalPromoCodePayement.Count,
			"data":  datas,
		})
	}
	promocodeDatas := []doc.PromoCode{}
	for _, data := range datas {
		promocode, err := CreatePromocodeResponse(&data)
		if err != nil {
			responses.ERROR(w, http.StatusUnprocessableEntity, err)
			return
		}
		promocodeDatas = append(promocodeDatas, *promocode)
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    promocodeDatas,
		Count:   totalPromoCodePayement.Count,
		Success: 1,
		Message: "Success",
		Total:   totalPromoCodePayement,
	})
}

// GetPromoCodeById godoc
// @Summary Get PromoCode by id
// @Description Get PromoCode by id
// @Tags PromoCode
// @Accept  json
// @Produce  json
// @Param id path int true "PromoCode id"
// @Success 200 {object} doc.PromoCode
// @Router /payment/promocode/{id} [get]
func (server *Server) GetPromoCodeById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataReceived, err := server.DB.FindByIdPromocode(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataReceived)
		return
	}
	promocodeResponse, err := CreatePromocodeResponse(&dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    promocodeResponse,
		Success: 1,
		Message: "Success",
	})
}

// UpdatePromoCode godoc
// @Summary Update a PromoCode
// @Description Update a PromoCode with the input payload
// @Tags PromoCode
// @Accept  json
// @Produce  json
// @Param id path int true "PromoCode id"
// @Param body body doc.PromoCode true "Update PromoCode"
// @Success 200 {object} doc.PromoCode
// @Router /payment/promocode/{id} [put]
func (server *Server) UpdatePromoCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	dataReceived, err := server.DB.FindByIdPromocode(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	err = json.Unmarshal(body, &dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	err = dataReceived.UpdateValidate()
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if server.DB.IsPromocodeExists(dataReceived.Code, uint(pid)) {
		responses.ERROR(w, http.StatusConflict, errors.New("code already exists"))
		return
	}
	dataCreated, err := server.DB.UpdatePromocode(dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataCreated)
		return
	}
	promocodeResponse, err := CreatePromocodeResponse(&dataCreated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    promocodeResponse,
		Success: 1,
		Message: "Success",
	})
}

// DeletePromoCode godoc
// @Summary Delete a PromoCode
// @Description Delete a PromoCode with the input payload
// @Tags PromoCode
// @Accept  json
// @Produce  json
// @Param id path int true "PromoCode id"
// @Success 204 {object} doc.PromoCode
// @Router /payment/promocode/{id} [delete]
func (server *Server) DeletePromoCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	promo, err := server.DB.FindByIdPromocode(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	if promo.Count != 0 {
		responses.ERROR(w, http.StatusBadRequest, errors.New("promocode is already used"))
		return
	}
	res, err := server.DB.DeletePromocode(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusNoContent, res)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Success: 1,
		Message: "Success",
	})
}

func (server *Server) GetPromoCodeByCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	dataReceived, err := server.DB.FindByPromoCode(vars["code"])
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataReceived)
		return
	}
	promocodeResponse, err := CreatePromocodeResponse(&dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    promocodeResponse,
		Success: 1,
		Message: "Success",
	})
}

func CreatePromocodeResponse(promocode *models.PromoCode) (*doc.PromoCode, error) {
	promocodeResponse := doc.PromoCode{}
	promocodeBytes, _ := json.Marshal(promocode)
	err := json.Unmarshal(promocodeBytes, &promocodeResponse)
	if err != nil {
		return nil, err
	}
	return &promocodeResponse, nil
}
