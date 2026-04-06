package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/checkout/session"
)

type StripeGateway struct {
	gateway models.Gateway
}

func NewStripeGateway(gateway models.Gateway) models.GatewayInterface {
	err := newStripe(gateway)
	if err != nil {
		logrus.Error("Stripe Error :: ", err)
	}
	return &StripeGateway{gateway: gateway}
}

func newStripe(gateway models.Gateway) error {
	keys := map[string]interface{}{}
	err := json.Unmarshal(gateway.Key.RawMessage, &keys)
	if err != nil {
		return err
	}
	if str, ok := keys["secret_key"].(string); ok {
		stripe.Key = str
	}
	if stripe.Key == "" {
		return errors.New("stripe key not found")
	}
	return nil
}

func (p *StripeGateway) GetForm(trans models.Transaction) (map[string]interface{}, error) {
	data := map[string]interface{}{}
	data["currency_code"] = "USD"
	data["item_name"] = trans.Title
	data["tid"] = trans.ID
	data["title"] = trans.Title
	data["amount"] = trans.Amount
	return data, nil
}

func (p *StripeGateway) ParseSuccess(r *http.Request) (models.GatewayResponse, error) {
	gatewayResponse := models.GatewayResponse{}
	tid := r.URL.Query().Get("txn_id")
	sessionID := r.URL.Query().Get("session_id")
	params := &stripe.CheckoutSessionParams{}
	result, err := session.Get(
		sessionID,
		params,
	)
	if err == nil {
		gatewayResponse.PayLoad = fmt.Sprint(result)
	}
	transactionid, _ := strconv.ParseUint(tid, 10, 64)
	gatewayResponse.TransID = uint(transactionid)
	gatewayResponse.RefID = sessionID
	gatewayResponse.PaymentMode = p.gateway.Name

	return gatewayResponse, nil
}

func (p *StripeGateway) ParseFailure(r *http.Request) (models.GatewayResponse, error) {
	gatewayResponse := models.GatewayResponse{}
	tid := r.URL.Query().Get("txn_id")
	transactionid, _ := strconv.ParseUint(tid, 10, 64)
	gatewayResponse.TransID = uint(transactionid)
	return gatewayResponse, nil
}

func GetPostUrl(gateway models.Gateway, trans models.Transaction) (string, error) {
	err := newStripe(gateway)
	if err != nil {
		return "", err
	}
	successURL := gateway.SuccessUrl + fmt.Sprintf("?success=true&txn_id=%d&session_id={CHECKOUT_SESSION_ID}", trans.ID)
	failureURL := gateway.FailureUrl + fmt.Sprintf("?canceled=true&txn_id=%d", trans.ID)
	amount := int64(trans.Amount) * 100
	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModePayment)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String("usd"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String(trans.Title),
					},
					UnitAmount: stripe.Int64(amount),
				},
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(failureURL),
	}
	s, err := session.New(params)
	if err != nil {
		return "", err
	}
	return s.URL, nil
}
