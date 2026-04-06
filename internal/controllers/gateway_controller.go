package controllers

import (
	"encoding/json"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"github.com/BerryBytes/01cloud-payments/internal/models/doc"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"io/ioutil"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
)

// CreateGateway godoc
// @Summary Create a new Gateway
// @Description Create a new Gateway with the input payload
// @Tags Gateway
// @Accept  json
// @Produce  json
// @Param body body doc.Gateway true "Create Gateway"
// @Success 201 {object} doc.Gateway
// @Router /payment/gateway [post]
func (server *Server) CreateGateway(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data := models.Gateway{}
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
	dataCreated, err := server.DB.CreateGateway(data)
	if err != nil {
		//formattedError := formaterror.FormatError(err.Error())
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataCreated)
		return
	}
	gatewayResponse, err := CreateGatewayResponse(&dataCreated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    gatewayResponse,
		Success: 1,
		Message: "Success",
	})
}

// GetGateway godoc
// @Summary Get Gateway
// @Description Get list of Gateway
// @Tags Gateway
// @Accept  json
// @Produce  json
// @Success 200 {array} doc.Gateway
// @Router /payment/gateway [get]
func (server *Server) GetGateway(w http.ResponseWriter, r *http.Request) {
	data, err := server.DB.FindAllGateway()
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, data)
		return
	}
	gatewayResponseList := []doc.Gateway{}
	for _, item := range data {
		gatewayResponse, err := CreateGatewayResponse(&item)
		if err != nil {
			log.Error(err)
			continue
		}
		gatewayResponseList = append(gatewayResponseList, *gatewayResponse)
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    gatewayResponseList,
		Success: 1,
		Message: "Success",
	})
}

func (server *Server) GetActiveGateway(w http.ResponseWriter, r *http.Request) {
	data, err := server.DB.FindActiveGateway()
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	resData := []map[string]interface{}{}
	for _, d := range data {
		msg, _ := json.Marshal(d)
		res := map[string]interface{}{}
		_ = json.Unmarshal(msg, &res)
		delete(res, "key")
		resData = append(resData, res)
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, resData)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    resData,
		Success: 1,
		Message: "Success",
	})
}

// GetGatewayById godoc
// @Summary Get Gateway by id
// @Description Get Gateway by id
// @Tags Gateway
// @Accept  json
// @Produce  json
// @Param id path int true "Gateway id"
// @Success 200 {object} doc.Gateway
// @Router /payment/gateway/{id} [get]
func (server *Server) GetGatewayById(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	dataReceived, err := server.DB.FindByIdGateway(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusOK, dataReceived)
		return
	}
	gatewayResponse, err := CreateGatewayResponse(&dataReceived)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Data:    gatewayResponse,
		Success: 1,
		Message: "Success",
	})
}

// UpdateGateway godoc
// @Summary Update a Gateway
// @Description Update a Gateway with the input payload
// @Tags Gateway
// @Accept  json
// @Produce  json
// @Param id path int true "Gateway id"
// @Param body body doc.Gateway true "Update Gateway"
// @Success 200 {object} doc.Gateway
// @Router /payment/gateway/{id} [put]
func (server *Server) UpdateGateway(w http.ResponseWriter, r *http.Request) {
	_, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	data, err := server.DB.FindByIdGateway(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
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
	dataUpdated, err := server.DB.UpdateGateway(data)
	if err != nil {
		//formattedError := formaterror.FormatError(err.Error())
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusCreated, dataUpdated)
		return
	}
	gatewayResponse, err := CreateGatewayResponse(&dataUpdated)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	responses.JSON(w, http.StatusCreated, models.Response{
		Data:    gatewayResponse,
		Success: 1,
		Message: "Success",
	})

}

// DeleteGateway godoc
// @Summary Delete a Gateway
// @Description Delete a Gateway with the input payload
// @Tags Gateway
// @Accept  json
// @Produce  json
// @Param id path int true "Gateway id"
// @Success 204 {object} doc.Gateway
// @Router /payment/gateway/{id} [delete]
func (server *Server) DeleteGateway(w http.ResponseWriter, r *http.Request) {
	_, err := strconv.ParseInt(r.Header.Get("x-user-id"), 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	vars := mux.Vars(r)
	pid, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	_, err = server.DB.DeleteGateway(uint(pid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	if !util.IsV2(r) {
		responses.JSON(w, http.StatusNoContent, "successfully deleted")
		return
	}
	responses.JSON(w, http.StatusOK, models.Response{
		Success: 1,
		Message: "Success",
	})
}

func CreateGatewayResponse(gateway *models.Gateway) (*doc.Gateway, error) {
	gatewayResponse := doc.Gateway{}
	deductionBytes, _ := json.Marshal(gateway)
	err := json.Unmarshal(deductionBytes, &gatewayResponse)
	if err != nil {
		return nil, err
	}
	return &gatewayResponse, nil
}
