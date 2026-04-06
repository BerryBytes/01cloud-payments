package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"net/http"
	"strconv"
)

type PayPalGateway struct {
	gateway models.Gateway
}

func NewPayPalGateway(gateway models.Gateway) models.GatewayInterface {
	return &PayPalGateway{gateway: gateway}
}

func (p *PayPalGateway) GetForm(trans models.Transaction) (map[string]interface{}, error) {
	data := map[string]interface{}{}
	keys := map[string]interface{}{}
	err := json.Unmarshal(p.gateway.Key.RawMessage, &keys)
	if err != nil {
		return data, err
	}
	data["business"] = fmt.Sprintf("%v", keys["business"])
	data["currency_code"] = "USD"
	data["item_name"] = trans.Title
	data["invoice"] = trans.ID
	data["custom"] = trans.ID
	data["return"] = trans.Gateway.SuccessUrl
	data["notify_url"] = fmt.Sprintf("%v", keys["notify_url"])
	data["cancel_return"] = trans.Gateway.FailureUrl
	data["amount"] = trans.Amount
	data["rm"] = 2          // Return Method 2 denotes POST Method
	data["cmd"] = "_xclick" //thus gives PayNow Button
	return data, nil
}

func (p *PayPalGateway) ParseSuccess(r *http.Request) (models.GatewayResponse, error) {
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
	transactionid, _ := strconv.ParseUint(r.FormValue("custom"), 10, 64)
	gatewayResponse.TransID = uint(transactionid)
	gatewayResponse.PaymentMode = r.FormValue("payment_type")
	gatewayResponse.RefID = r.FormValue("txn_id")
	gatewayResponse.PayLoad = r.Form.Encode()
	return gatewayResponse, nil
}

func (p *PayPalGateway) ParseFailure(r *http.Request) (models.GatewayResponse, error) {
	gatewayResponse := models.GatewayResponse{}
	if r.Method == http.MethodPost {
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
	transactionid, _ := strconv.ParseUint(r.FormValue("custom"), 10, 64)
	gatewayResponse.TransID = uint(transactionid)
	gatewayResponse.PayLoad = r.Form.Encode()
	return gatewayResponse, nil
}
