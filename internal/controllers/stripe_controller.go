package controllers

import (
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/util"
	"github.com/BerryBytes/01cloud-payments/pkg/responses"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

func (server *Server) LoadCheckoutForm(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	amount := r.FormValue("amount")
	id := r.FormValue("tid")
	tid, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	if amount == "" {
		responses.ERROR(w, http.StatusUnprocessableEntity, errors.New("amount is required"))
		return
	}
	totalAmount, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	transactionData, err := server.DB.FindByIdTransaction(uint(tid))
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	transactionData.Title = title
	_, err = server.DB.FindUserByID(uint(transactionData.UserID))
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	gateway, err := server.DB.FindByCodeGateway("stripe")
	if err != nil {
		responses.ERROR(w, http.StatusNotFound, err)
		return
	}
	if totalAmount != transactionData.Amount {
		responses.ERROR(w, http.StatusUnprocessableEntity, err)
		return
	}
	postUrl, err := util.GetPostUrl(gateway, transactionData)
	if err != nil {
		responses.ERROR(w, http.StatusInternalServerError, err)
		return
	}
	logrus.Debug("stripe payment URL :: ", postUrl)
	//http.Redirect(w, r, postUrl, http.StatusSeeOther)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(fmt.Sprintf("<meta http-equiv='refresh' content='1;url=%s'/><h1 align='center'>Redirecting to stripe page</h1>", postUrl)))
}
