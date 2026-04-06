package util

import (
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type PayUGateway struct {
	gateway models.Gateway
}

func NewPayUGateway(gateway models.Gateway) models.GatewayInterface {
	return &PayUGateway{gateway: gateway}
}

func (p *PayUGateway) GetForm(trans models.Transaction) (map[string]interface{}, error) {
	var err error
	var data map[string]interface{}
	err = json.Unmarshal(trans.Gateway.Key.RawMessage, &data)
	if err != nil {
		return data, err
	}
	salt := fmt.Sprintf("%v", data["salt"])
	merchantKey := fmt.Sprintf("%v", data["key"])
	payuData := models.PayUPaymentRequest{}
	userData := trans.User
	rand.Seed(time.Now().Unix())
	payuData.Txnid = fmt.Sprintf("%v", rand.Int31())
	payuData.Amount = fmt.Sprintf("%v", trans.Amount)
	payuData.Key = merchantKey
	payuData.ServiceProvider = "payu_paisa"
	payuData.ProductInfo = "01Cloud Package"
	payuData.Surl = trans.Gateway.SuccessUrl
	payuData.Furl = trans.Gateway.FailureUrl
	payuData.FirstName = userData.FirstName
	payuData.Email = userData.Email
	payuData.TransactionID = strconv.FormatUint(uint64(trans.ID), 10)
	var hashString = payuData.Key + "|" + payuData.Txnid + "|" + payuData.Amount + "|" + payuData.ProductInfo + "|" + payuData.FirstName + "|" + payuData.Email + "|" + payuData.TransactionID + "|" + "|||||||||" + salt
	sha_512 := sha512.New()

	_, err = sha_512.Write([]byte(hashString))
	if err != nil {
		log.Print(err)
	}
	var final_key = fmt.Sprintf("%x", sha_512.Sum(nil))
	fmt.Println(final_key)
	payuData.Hash = final_key
	payload, _ := json.Marshal(payuData)
	err = json.Unmarshal(payload, &data)
	if err != nil {
		log.Print(err)
	}
	return data, nil
}

func (p *PayUGateway) ParseSuccess(r *http.Request) (models.GatewayResponse, error) {
	gatewayResponse := models.GatewayResponse{}
	if r.Method == http.MethodGet {
		return gatewayResponse, errors.New("invalid method")
	}
	var err error
	var keys map[string]interface{}
	err = json.Unmarshal(p.gateway.Key.RawMessage, &keys)
	if err != nil {
		return gatewayResponse, err
	}
	var SALT = fmt.Sprintf("%v", keys["salt"])
	var referer = fmt.Sprintf("%v", keys["referer"])
	if len(referer) > 0 && r.Referer() != referer {
		return gatewayResponse, errors.New("invalid referer")
	}
	response := models.PayUPaymentResponse{
		Key:           r.FormValue("key"),
		Txnid:         r.FormValue("txnid"),
		FirstName:     r.FormValue("firstname"),
		Phone:         r.FormValue("phone"),
		Hash:          r.FormValue("hash"),
		Amount:        r.FormValue("amount"),
		ProductInfo:   r.FormValue("productinfo"),
		Email:         r.FormValue("email"),
		Status:        r.FormValue("status"),
		RefrenceID:    r.FormValue("mihpayid"),
		PaymentMode:   r.FormValue("mode"),
		TransactionID: r.FormValue("udf1"),
	}
	hash := SALT + "|" + response.Status + "||||||||||" + response.TransactionID + "|" + response.Email + "|" + response.FirstName + "|" + response.ProductInfo + "|" + response.Amount + "|" + response.Txnid + "|" + response.Key
	sha_512 := sha512.New()
	_, err = sha_512.Write([]byte(hash))
	if err != nil {
		return gatewayResponse, err
	}
	var fhash = fmt.Sprintf("%x", sha_512.Sum(nil))
	if fhash != response.Hash {
		return models.GatewayResponse{}, errors.New("transaction error")
	}
	transactionid, _ := strconv.ParseUint(response.TransactionID, 10, 64)
	gatewayResponse.TransID = uint(transactionid)
	gatewayResponse.PaymentMode = response.PaymentMode
	gatewayResponse.RefID = response.RefrenceID
	gatewayResponse.PayLoad = r.Form.Encode()
	return gatewayResponse, nil
}

func (p *PayUGateway) ParseFailure(r *http.Request) (models.GatewayResponse, error) {
	gatewayResponse := models.GatewayResponse{}
	if r.Method == http.MethodGet {
		return gatewayResponse, errors.New("invalid method")
	}
	keys := map[string]interface{}{}
	err := json.Unmarshal(p.gateway.Key.RawMessage, &keys)
	if err != nil {
		return gatewayResponse, err
	}
	var referer = fmt.Sprintf("%v", keys["referer"])
	if len(referer) > 0 && r.Referer() != referer {
		return gatewayResponse, errors.New("invalid referer")
	}
	transactionid, _ := strconv.ParseUint(r.FormValue("udf1"), 10, 64)
	gatewayResponse.TransID = uint(transactionid)
	gatewayResponse.PayLoad = r.Form.Encode()
	return gatewayResponse, nil
}
