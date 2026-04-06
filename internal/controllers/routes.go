package controllers

import (
	"github.com/BerryBytes/01cloud-payments/internal/middleware"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
)

func (server *Server) setJSON(path string, next func(http.ResponseWriter, *http.Request), method string) {
	server.Router.HandleFunc(path, middleware.SetMiddlewareJSON(next)).Methods(method, "OPTIONS")
}
func (server *Server) setAdmin(path string, next func(http.ResponseWriter, *http.Request), method string) {
	server.setJSON(path, middleware.SetAdminMiddlewareAuthentication(next), method)
}

func (server *Server) initializeRoutes() {

	server.Router.PathPrefix("/payment/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/payment/swagger/doc.json"), //The url pointing to API definition
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("#swagger-ui"),
	))
	server.setJSON("/payment/invoice", server.GetInvoice, "GET")
	server.setAdmin("/payment/invoices", server.GetFilterInvoice, "GET")
	server.setJSON("/payment/invoice/{id}", server.GetInvoiceById, "GET")
	server.setJSON("/payment/invoice/{id}", server.UpdateInvoice, "PUT")
	server.setJSON("/payment/invoice/{id}", server.DeleteInvoice, "DELETE")
	server.setJSON("/payment/invoice/{id}/pdf", server.GenerateInvoicePdf, "GET")
	server.setJSON("/payment/invoice/{id}/download", server.DownloadInvoice, "GET")

	//cron endpoints
	server.setJSON("/payment/createinvoicehistory", server.CreateInvoiceHistory, "POST")
	server.setJSON("/payment/checkpayment", server.CheckPayment, "POST")

	server.setJSON("/payment/deduction", server.CreateDeduction, "POST")
	server.setAdmin("/payment/deduction", server.GetFilterDeduction, "GET")
	server.setJSON("/payment/deduction/{id}", server.GetDeductionById, "GET")
	server.setJSON("/payment/deduction/{id}", server.UpdateDeduction, "PUT")
	server.setJSON("/payment/deduction/{id}", server.DeleteDeduction, "DELETE")

	server.setJSON("/payment/threshold", server.CreateThreshold, "PUT")
	server.setJSON("/payment/threshold", server.GetThreshold, "GET")
	server.setJSON("/payment/threshold/{id}", server.GetThresholdById, "GET")
	server.setJSON("/payment/threshold/{id}", server.UpdateThreshold, "PUT")
	server.setJSON("/payment/threshold/{id}", server.DeleteThreshold, "DELETE")

	server.setAdmin("/payment/promocode", server.CreatePromoCode, "POST")
	server.setAdmin("/payment/promocode", server.GetPromoCode, "GET")
	server.setAdmin("/payment/promocode/{id}", server.GetPromoCodeById, "GET")
	server.setJSON("/payment/promocode/code/{code}", server.GetPromoCodeByCode, "GET")
	server.setAdmin("/payment/promocode/{id}", server.UpdatePromoCode, "PUT")
	server.setAdmin("/payment/promocode/{id}", server.DeletePromoCode, "DELETE")

	server.setAdmin("/payment/gateway", server.CreateGateway, "POST")
	server.setAdmin("/payment/gateway-all", server.GetGateway, "GET")
	server.setJSON("/payment/gateway", server.GetActiveGateway, "GET")
	server.setJSON("/payment/gateway/{id}", server.GetGatewayById, "GET")
	server.setAdmin("/payment/gateway/{id}", server.UpdateGateway, "PUT")
	server.setAdmin("/payment/gateway/{id}", server.DeleteGateway, "DELETE")

	server.setJSON("/payment/paymenthistory", server.GetPaymentHistory, "GET")
	server.setAdmin("/payment/paymenthistories", server.GetPaymentHistories, "GET")
	server.setJSON("/payment/invoiceitems", server.GetInvoiceItems, "GET")
	server.setJSON("/payment/invoiceitems/{id}", server.GetInvoiceItemsById, "GET")
	server.setJSON("/payment/invoiceitems/{id}", server.UpdateInvoiceItems, "PUT")
	server.setJSON("/payment/invoiceitems/{id}", server.DeleteInvoiceItems, "DELETE")
	server.setJSON("/payment/invoiceitems/invoice/{id}", server.GetInvoiceItemsByInvoiceId, "GET")

	// server.Router.HandleFunc("/payment/transaction", server.CreateTransaction).Methods("POST")
	server.setAdmin("/payment/transaction", server.GetTransaction, "GET")
	// server.Router.HandleFunc("/payment/transaction/{id}", server.GetTransactionById).Methods("GET")

	server.setJSON("/payment/paymentsetting", server.CreatePaymentSetting, "PUT")
	server.setJSON("/payment/paymentsetting", server.GetPaymentSetting, "GET")
	server.setAdmin("/payment/admin/setting/{id}", server.GetPaymentSettingById, "GET")
	server.setAdmin("/payment/admin/setting/{id}", server.UpdatePaymentSetting, "PUT")
	server.setAdmin("/payment/admin/setting/{id}", server.DeletePaymentSetting, "DELETE")

	server.setJSON("/payment/init/{code}", server.PayNowRequest, "GET")
	server.setJSON("/payment/success/{code}", server.PaymentSuccess, "POST")
	server.setJSON("/payment/success/{code}", server.PaymentSuccess, "GET")
	server.setJSON("/payment/failure/{code}", server.PaymentFailure, "POST")
	server.setJSON("/payment/failure/{code}", server.PaymentFailure, "GET")
	server.setJSON("/payment/checkout/stripe", server.LoadCheckoutForm, "POST")

	server.setJSON("/payment/rates", server.GetRate, "GET")
	server.setJSON("/payment/rates", server.UpdateRate, "PUT")
}
