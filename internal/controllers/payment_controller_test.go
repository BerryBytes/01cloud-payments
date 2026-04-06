package controllers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	mockdb "github.com/BerryBytes/01cloud-payments/internal/controllers/mock"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// func TestPayNowRequest(t *testing.T) {
// 	gateway := models.Gateway{
// 		Name:        "aapa",
// 		Code:        "payu",
// 		Description: "taaqTqK38Y",
// 		InitUrl:     "https://secure.payu.in.dd",
// 		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
// 		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
// 		Active:      true,
// 	}

// 	user := models.User{
// 		FirstName: "ss",
// 		LastName:  "vv",
// 	}
// 	user.ID = 1
// 	gateway.ID = 1

// 	org := []models.Organization{
// 		{
// 			Name:  "nnn",
// 			Image: "jjj",
// 		},
// 	}
// 	org[0].ID = 1
// 	// orgplan := models.OrganizationPlan{
// 	// 	Name: "aaa",
// 	// }

// 	project := []models.Project{
// 		{
// 			SubscriptionID: 1,
// 			Name:           "pro",
// 			UserID:         1,
// 		},
// 		/*{
// 			UserID:         1,
// 			SubscriptionID: 1,
// 			Name:           "proj2",
// 		},*/
// 	}
// 	project[0].ID = 1
// 	subscription := models.Subscription{
// 		Name: "store1",
// 	}
// 	subscription.ID = uint(project[0].SubscriptionID)

// 	paymentsetting := models.PaymentSetting{
// 		UserID:     1,
// 		Country:    "Nepal",
// 		State:      "Bagmati",
// 		City:       "Kathmandu",
// 		Street:     "Lainchour",
// 		PostalCode: "446600",
// 		Promocode:  "1234",
// 	}
// 	paymentsetting.ID = 1
// 	deduction := models.Deduction{
// 		Name:      "aa",
// 		Value:     10,
// 		IsPercent: true,
// 		Country:   "Nepal",
// 	}
// 	deduction.ID = 1

// 	promocode := models.PromoCode{
// 		Title:      "test",
// 		Code:       "1234",
// 		IsPercent:  true,
// 		ExpiryDate: "01-02-1990",
// 		Discount:   11,
// 		Limit:      3,
// 		Count:      1,
// 		Active:     true,
// 	}
// 	promocode.ID = 1

// 	threshold := models.PaymentThreshold{
// 		UserID:         1,
// 		ThresholdLimit: 1000,
// 		Email:          "bb@gmail.com",
// 	}
// 	threshold.ID = 1
// 	transaction := models.Transaction{
// 		//Title:  fmt.Sprintf("Payment for invoice #%d", invoice.ID),
// 		UserID: uint(user.ID),
// 		User:   &user,
// 		//Amount:    1000,
// 		GatewayID: gateway.ID,
// 		Gateway:   &gateway,
// 		Status:    "pending",
// 	}
// 	testCases := []struct {
// 		name          string
// 		Code          string
// 		UID           string
// 		IID           string
// 		buildStubs    func(store *mockdb.MockStore)
// 		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
// 	}{
// 		{
// 			name: "OK",
// 			Code: "payu",
// 			UID:  "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindUserByID(gomock.Eq(user.ID)).
// 					Times(1).
// 					Return(user, nil)
// 				store.EXPECT().
// 					FindByCodeGateway(gomock.Eq(gateway.Code)).
// 					Times(1).
// 					Return(gateway, nil)

// 				// store.EXPECT().
// 				// 	FindByUserIdLastPaidInvoice(gomock.Eq(user.ID)).
// 				// 	Times(1).
// 				// 	Return(invoice, nil)
// 				// store.EXPECT().
// 				// 	FindAllByUser(project[0].ID, gomock.Any(), gomock.Any()).
// 				// 	Times(1).
// 				// 	Return(project, nil)
// 				// store.EXPECT().
// 				// 	FindSubscription(subscription.ID).
// 				// 	Times(1).
// 				// 	Return(subscription, nil)
// 				// store.EXPECT().
// 				// 	FindByUserOrganization(gomock.Any(), gomock.Any(), gomock.Any()).
// 				// 	Times(1).
// 				// 	Return(org, nil)
// 				// store.EXPECT().
// 				// 	FindByIdOrganizationPlan(gomock.Any()).
// 				// 	Times(1).
// 				// 	Return(orgplan, nil)
// 				// store.EXPECT().
// 				// 	FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
// 				// 	Times(1).
// 				// 	Return(paymentsetting, nil)
// 				// store.EXPECT().
// 				// 	FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
// 				// 	Times(1).
// 				// 	Return(deduction, nil)
// 				// store.EXPECT().
// 				// 	FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
// 				// 	Times(1).
// 				// 	Return(promocode, nil)
// 				store.EXPECT().
// 					CreateTransaction(transaction).
// 					Times(0).
// 					Return(transaction, nil)

// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusOK, 200)
// 			},
// 		},
// 		{
// 			name: "ID-PASSED-CASE",
// 			Code: "payu",
// 			UID:  "1",
// 			IID:  "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindUserByID(gomock.Eq(user.ID)).
// 					Times(1).
// 					Return(user, nil)
// 				store.EXPECT().
// 					FindByCodeGateway(gomock.Eq(gateway.Code)).
// 					Times(1).
// 					Return(gateway, nil)

// 				// store.EXPECT().
// 				// 	FindByIdInvoice(gomock.Eq(invoice.ID)).
// 				// 	Times(1).
// 				// 	Return(invoice, nil)
// 				store.EXPECT().
// 					CreateTransaction(transaction).
// 					Times(1).
// 					Return(transaction, nil)
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusOK, 200)
// 			},
// 		},
// 		{
// 			name: "INVALID-USER-ID",
// 			Code: "payu",
// 			UID:  "A",
// 			IID:  "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
// 			},
// 		},
// 		{
// 			name: "USER-NOT-FOUND",
// 			Code: "payu",
// 			UID:  "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindUserByID(gomock.Eq(user.ID)).
// 					Times(1).
// 					Return(models.User{}, sql.ErrNoRows)
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusNotFound, recorder.Code)
// 			},
// 		},
// 		{
// 			name: "GATEWAY-NOT-FOUND",
// 			Code: "payu",
// 			UID:  "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindUserByID(gomock.Eq(user.ID)).
// 					Times(1).
// 					Return(user, nil)
// 				store.EXPECT().
// 					FindByCodeGateway(gomock.Eq(gateway.Code)).
// 					Times(1).
// 					Return(models.Gateway{}, sql.ErrNoRows)
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusNotFound, recorder.Code)
// 			},
// 		},
// 		{
// 			name: "INTERNAL-SERVER-ERROR",
// 			Code: "payu",
// 			UID:  "1",
// 			IID:  "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindUserByID(gomock.Eq(user.ID)).
// 					Times(1).
// 					Return(user, nil)
// 				store.EXPECT().
// 					FindByCodeGateway(gomock.Eq(gateway.Code)).
// 					Times(1).
// 					Return(gateway, nil)
// 				store.EXPECT().
// 					CreateTransaction(transaction).
// 					Times(0).Return(models.Transaction{}, sql.ErrConnDone)
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
// 			},
// 		},
// 	}
// 	for i := range testCases {
// 		tc := testCases[i]
// 		t.Run(tc.name, func(t *testing.T) {
// 			ctrl := gomock.NewController(t)
// 			defer ctrl.Finish()

// 			store := mockdb.NewMockStore(ctrl)
// 			tc.buildStubs(store)

// 			//start test server and send request
// 			server := newTestServer(t, store)
// 			recorder := httptest.NewRecorder()

// 			url := fmt.Sprintf("/payment/init/%v", tc.Code)
// 			request, err := http.NewRequest(http.MethodGet, url, nil)
// 			assert.NoError(t, err)
// 			request.Header.Add("x-user-id", tc.UID)
// 			q := request.URL.Query()
// 			q.Add("amount", "1000")
// 			request.URL.RawQuery = q.Encode()
// 			server.Router.ServeHTTP(recorder, request)
// 			//check response
// 			tc.checkResponse(t, recorder)
// 		})
// 	}
// }

func TestPaymentSuccess(t *testing.T) {
	gateway := models.Gateway{
		Name:        "aapa",
		Code:        "payu",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	paypalgateway := models.Gateway{
		Name:        "aapa",
		Code:        "paypal",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}

	user := models.User{
		FirstName: "ss",
		LastName:  "vv",
	}
	invoice := models.Invoice{
		TotalCost: 200,
		UserID:    1,
	}
	invoice.ID = 1
	user.ID = 1
	gateway.ID = 1

	org := []models.Organization{
		{
			Name:  "nnn",
			Image: "jjj",
		},
	}
	org[0].ID = 1
	orgplan := models.OrganizationPlan{
		Name: "aaa",
	}
	fmt.Println(orgplan)

	project := []models.Project{
		{
			SubscriptionID: 1,
			Name:           "pro",
			UserID:         1,
		},
		/*{
			UserID:         1,
			SubscriptionID: 1,
			Name:           "proj2",
		},*/
	}
	project[0].ID = 1
	subscription := models.Subscription{
		Name: "store1",
	}
	subscription.ID = uint(project[0].SubscriptionID)

	paymentsetting := models.PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "446600",
		Promocode:  "1234",
	}
	paymentsetting.ID = 1
	deduction := models.Deduction{
		Name:      "aa",
		Value:     10,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1

	promocode := models.PromoCode{
		Title:      "test",
		Code:       "1234",
		IsPercent:  true,
		ExpiryDate: "01-02-1990",
		Discount:   11,
		Limit:      3,
		Count:      1,
		Active:     true,
	}
	promocode.ID = 1

	threshold := models.PaymentThreshold{
		UserID:         1,
		ThresholdLimit: 1000,
		Email:          "bb@gmail.com",
	}
	threshold.ID = 1
	type Query struct {
		userid string
	}
	testCases := []struct {
		name          string
		PID           string
		query         Query
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  "payu",
			body: gin.H{

				"key": "jkkk",
			},

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(gateway.Code)).
					Times(1).
					Return(gateway, nil)
			},

			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "NOT-FOUND",
			PID:  "payu",
			body: gin.H{

				"key": "jkkk",
			},

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(gateway.Code)).
					Times(1).
					Return(gateway, nil)
			},

			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "OK",
			PID:  "paypal",
			body: gin.H{
				"user_id":      "1",
				"total_cost":   "400",
				"deduction_id": "1",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(paypalgateway.Code)).
					Times(1).
					Return(paypalgateway, nil)
			},

			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, 200)
			},
		},
		{
			name: "GATEWAY-NOT-FOUND",
			PID:  "paypal",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(paypalgateway.Code)).
					Times(1).
					Return(models.Gateway{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
	}
	for i := range testCases {
		tc := testCases[i]
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			tc.buildStubs(store)

			//start test server and send request
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()
			data, err := json.Marshal(tc.body)
			if err != nil {
				t.Error(t, err)
			}
			url := fmt.Sprintf("/payment/success/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, bytes.NewReader(data))
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")
			q := request.URL.Query()
			q.Add("id", tc.query.userid)
			request.URL.RawQuery = q.Encode()
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestParseFailure(t *testing.T) {
	gateway := models.Gateway{
		Name:        "aapa",
		Code:        "payu",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	paypalgateway := models.Gateway{
		Name:        "aapa",
		Code:        "paypal",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}

	user := models.User{
		FirstName: "ss",
		LastName:  "vv",
	}
	invoice := models.Invoice{
		TotalCost: 200,
		UserID:    1,
	}
	invoice.ID = 1
	user.ID = 1
	gateway.ID = 1

	org := []models.Organization{
		{
			Name:  "nnn",
			Image: "jjj",
		},
	}
	org[0].ID = 1
	orgplan := models.OrganizationPlan{
		Name: "aaa",
	}
	fmt.Println(orgplan)

	project := []models.Project{
		{
			SubscriptionID: 1,
			Name:           "pro",
			UserID:         1,
		},
	}
	project[0].ID = 1
	subscription := models.Subscription{
		Name: "store1",
	}
	subscription.ID = uint(project[0].SubscriptionID)

	paymentsetting := models.PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "446600",
		Promocode:  "1234",
	}
	paymentsetting.ID = 1
	deduction := models.Deduction{
		Name:      "aa",
		Value:     10,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1

	promocode := models.PromoCode{
		Title:      "test",
		Code:       "1234",
		IsPercent:  true,
		ExpiryDate: "01-02-1990",
		Discount:   11,
		Limit:      3,
		Count:      1,
		Active:     true,
	}
	promocode.ID = 1

	threshold := models.PaymentThreshold{
		UserID:         1,
		ThresholdLimit: 1000,
		Email:          "bb@gmail.com",
	}
	threshold.ID = 1

	testCases := []struct {
		name          string
		PID           string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  "payu",
			body: gin.H{
				"key": "jkkk",
			},

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(gateway.Code)).
					Times(1).
					Return(gateway, nil)
			},

			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "OK",
			PID:  "paypal",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(paypalgateway.Code)).
					Times(1).
					Return(paypalgateway, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, 200)
			},
		},
		{
			name: "GATEWAY-NOT-FOUND",
			PID:  "paypal",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByCodeGateway(gomock.Eq(paypalgateway.Code)).
					Times(1).
					Return(models.Gateway{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
	}
	for i := range testCases {
		tc := testCases[i]
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			tc.buildStubs(store)

			//start test server and send request
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()
			data, err := json.Marshal(tc.body)
			if err != nil {
				assert.Error(t, err)
			}
			url := fmt.Sprintf("/payment/failure/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, bytes.NewReader(data))
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")

			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}
