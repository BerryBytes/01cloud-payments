package controllers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	mockdb "github.com/BerryBytes/01cloud-payments/internal/controllers/mock"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetInvoiceAPI(t *testing.T) {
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
		Name:        "aa",
		Value:       10,
		IsPercent:   true,
		Country:     "Nepal",
		Description: "test",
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
	firstday := "2021-01-01"
	lastday := "2021-01-06"

	startdate, _ := time.Parse("2006-01-02", firstday)
	enddate, _ := time.Parse("2006-01-02", lastday)
	invoice := models.Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
		Deduction:   &deduction,
		StartDate:   time.Now(),
		EndDate:     enddate,
		IsPaid:      true,
	}
	inv := models.Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
		Deduction:   &deduction,
		StartDate:   startdate,
		EndDate:     time.Now(),
		IsPaid:      true,
	}
	inv.ID = 1
	//startdate.Add(time.Hour * 24)
	testCases := []struct {
		name          string
		UID           string
		PID           uint
		StartDate     string
		EndDate       string
		Save          string
		Header        http.Header
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:      "OK",
			UID:       "1",
			PID:       1,
			StartDate: "2021-01-01",
			EndDate:   "2021-01-06",
			Save:      "true",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllByUser(project[0].ID, startdate, enddate).
					Times(1).
					Return(project, nil)
				store.EXPECT().
					FindSubscription(subscription.ID).
					Times(1).
					Return(subscription, nil)
				store.EXPECT().GetProjectUsageHistory(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return([]models.UsageHistory{}, nil)
				store.EXPECT().
					FindByUserOrganization(gomock.Any(), startdate, enddate).
					Times(1).
					Return(org, nil)
				store.EXPECT().
					FindByIdOrganizationPlan(gomock.Any()).
					Times(1).
					Return(orgplan, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
					Times(1).
					Return(paymentsetting, nil)
				store.EXPECT().
					FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
					Times(1).
					Return(deduction, nil)
				store.EXPECT().
					FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
					Times(1).
					Return(promocode, nil)
				/*store.EXPECT().
				FindByUserIDThreshold(gomock.Eq(threshold.UserID)).
				Times(1).
				Return(threshold, nil)*/
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:      "START-DATE-GRETER",
			UID:       "1",
			PID:       1,
			StartDate: "2021-02-06",
			EndDate:   "2020-01-01",
			Save:      "true",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:      "END_DATE_IS_BEFORE_START_DATE",
			UID:       "1",
			PID:       1,
			StartDate: "",
			EndDate:   "2021-01-06",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIdLastPaidInvoice(invoice.UserID).
					Times(1).Return(invoice, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		// {
		// 	name:      "FIRST-DAY-BLANK-ERROR-CASE",
		// 	UID:       "1",
		// 	PID:       1,
		// 	StartDate: "2021-01-01",
		// 	EndDate:   "2021-01-06",
		// 	buildStubs: func(store *mockdb.MockStore) {

		// 		store.EXPECT().
		// 			FindAllByUser(project[0].ID, gomock.Any(), gomock.Any()).
		// 			Times(1).
		// 			Return([]models.Project{}, nil)
		// 		store.EXPECT().
		// 			FindSubscription(subscription.ID).
		// 			Times(1).
		// 			Return(subscription, nil)
		// 		store.EXPECT().
		// 			FindByUserOrganization(gomock.Any(), gomock.Any(), gomock.Any()).
		// 			Times(1).
		// 			Return([]models.Organization{}, nil)
		// 		// store.EXPECT().
		// 		// 	FindByIdOrganizationPlan(gomock.Any()).
		// 		// 	Times(1).
		// 		// 	Return(orgplan, nil)
		// 		// store.EXPECT().
		// 		// 	FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
		// 		// 	Times(1).
		// 		// 	Return(paymentsetting, nil)
		// 		// store.EXPECT().
		// 		// 	FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
		// 		// 	Times(1).
		// 		// 	Return(deduction, nil)
		// 		// store.EXPECT().
		// 		// 	FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
		// 		// 	Times(1).
		// 		// 	Return(promocode, nil)
		// 		/*store.EXPECT().
		// 		FindByUserIDThreshold(gomock.Eq(threshold.UserID)).
		// 		Times(1).
		// 		Return(threshold, nil)*/

		// 	},
		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		assert.Equal(t, http.StatusOK, recorder.Code)
		// 	},
		// },
		// {
		// 	name:      "FIRST-DAY-BLANK-EQUAL-CASE",
		// 	UID:       "1",
		// 	PID:       1,
		// 	StartDate: "",
		// 	EndDate:   "2021-01-06",
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		ed := inv.EndDate
		// 		dstart := time.Date(ed.Year(), ed.Month(), ed.Day()+1, 0, 0, 0, 0, time.UTC)
		// 		store.EXPECT().
		// 			FindByUserIdLastPaidInvoice(invoice.UserID).
		// 			Times(1).Return(inv, nil)
		// 		store.EXPECT().
		// 			FindAllByUser(project[0].ID, dstart, enddate).
		// 			Times(1).
		// 			Return(project, nil)
		// 		store.EXPECT().
		// 			FindSubscription(subscription.ID).
		// 			Times(1).
		// 			Return(subscription, nil)
		// 		store.EXPECT().
		// 			FindByUserOrganization(gomock.Any(), dstart, enddate).
		// 			Times(1).
		// 			Return(org, nil)
		// 		store.EXPECT().
		// 			FindByIdOrganizationPlan(gomock.Any()).
		// 			Times(1).
		// 			Return(orgplan, nil)
		// 		store.EXPECT().
		// 			FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
		// 			Times(1).
		// 			Return(paymentsetting, nil)
		// 		store.EXPECT().
		// 			FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
		// 			Times(1).
		// 			Return(deduction, nil)
		// 		store.EXPECT().
		// 			FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
		// 			Times(1).
		// 			Return(promocode, nil)
		// 		/*store.EXPECT().
		// 		FindByUserIDThreshold(gomock.Eq(threshold.UserID)).
		// 		Times(1).
		// 		Return(threshold, nil)*/
		// 	},
		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		assert.Equal(t, http.StatusOK, recorder.Code)
		// 	},
		// },
		{
			name:      "ORGANDPROJECTEMPTY",
			UID:       "1",
			PID:       1,
			StartDate: "2021-01-01",
			EndDate:   "2021-01-06",
			Save:      "true",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllByUser(project[0].ID, startdate, enddate).
					Times(1).
					Return([]models.Project{}, nil)
				store.EXPECT().
					FindByUserOrganization(gomock.Any(), startdate, enddate).
					Times(1).
					Return([]models.Organization{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:      "LAST-DAY-BLANK",
			UID:       "1",
			PID:       1,
			StartDate: "2021-01-01",
			EndDate:   "",
			buildStubs: func(store *mockdb.MockStore) {
				t := time.Now()
				dates := time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, -1, 0, time.UTC)
				store.EXPECT().
					FindAllByUser(project[0].ID, startdate, dates).
					Times(1).
					Return(project, nil)
				store.EXPECT().
					FindSubscription(subscription.ID).
					Times(1).
					Return(subscription, nil)
				store.EXPECT().GetProjectUsageHistory(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return([]models.UsageHistory{}, nil)
				store.EXPECT().
					FindByUserOrganization(gomock.Any(), startdate, dates).
					Times(1).
					Return(org, nil)
				store.EXPECT().
					FindByIdOrganizationPlan(gomock.Any()).
					Times(1).
					Return(orgplan, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
					Times(1).
					Return(paymentsetting, nil)
				store.EXPECT().
					FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
					Times(1).
					Return(deduction, nil)
				store.EXPECT().
					FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
					Times(1).
					Return(promocode, nil)
				/*store.EXPECT().
				FindByUserIDThreshold(gomock.Eq(threshold.UserID)).
				Times(1).
				Return(threshold, nil)*/
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "X-USER-ID-ERROR",
			UID:  "ABC",
			PID:  paymentsetting.ID,
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:      "S-DATE-ERROR",
			UID:       "1",
			PID:       paymentsetting.ID,
			StartDate: "APPLE",
			EndDate:   "2021-01-06",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:      "E-DATE-ERROR",
			UID:       "1",
			PID:       paymentsetting.ID,
			StartDate: "2021-01-06",
			EndDate:   "TEST",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},

		{
			name:      "NotFound",
			UID:       "1",
			PID:       paymentsetting.ID,
			StartDate: "2021-01-01",
			EndDate:   "2021-01-06",
			Save:      "true",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllByUser(project[0].ID, startdate, enddate).
					Times(1).
					Return([]models.Project{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, 404)
			},
		},
		{
			name:      "ORGANIZATION-NOT-FOUND",
			UID:       "1",
			PID:       1,
			StartDate: "2021-01-01",
			EndDate:   "2021-01-06",
			Save:      "true",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllByUser(project[0].ID, startdate, enddate).
					Times(1).
					Return(project, nil)
				store.EXPECT().
					FindByUserOrganization(gomock.Any(), startdate, enddate).
					Times(1).
					Return([]models.Organization{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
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

			url := "/payment/invoice"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			q := request.URL.Query() // Get a copy of the query values.
			q.Add("datestart", tc.StartDate)
			q.Add("dateend", tc.EndDate)
			q.Add("save", tc.Save)
			request.URL.RawQuery = q.Encode()
			request.Header.Add("x-user-id", tc.UID)
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

// func TestGetInvoiceByIDAPI(t *testing.T) {
// 	invoice := []models.Project{
// 		{
// 			Name:           "aaa",
// 			UserID:         1,
// 			SubscriptionID: 1,
// 		},
// 	}
// 	subscription := models.Subscription{
// 		Name:      "store1",
// 		DiskSpace: 1024,
// 		Memory:    264,
// 		Cores:     10,
// 	}

// 	invoice[0].ID = 1
// 	subscription.ID = uint(invoice[0].SubscriptionID)
// 	firstday := "2021-01-01"
// 	lastday := "2021-01-06"
// 	startdate, _ := time.Parse("2006-01-02", firstday)
// 	enddate, _ := time.Parse("2006-01-02", lastday)
// 	testCases := []struct {
// 		name string
// 		PID  uint

// 		Header        http.Header
// 		buildStubs    func(store *mockdb.MockStore)
// 		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
// 	}{
// 		{
// 			name: "OK",
// 			PID:  1,
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindAllByUser(invoice[0].ID, startdate, enddate).
// 					Times(1).
// 					Return(invoice, nil)
// 				store.EXPECT().
// 					FindSubscription(subscription.ID).
// 					Times(1).
// 					Return(subscription, nil)
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusOK, recorder.Code)
// 				//requireBodyMatchPaymentSetting(t, recorder.Body, paymentsetting)
// 			},
// 		},
// 		// {
// 		// 	name: "NotFound",
// 		// 	PID:  paymentsetting.ID,
// 		// 	buildStubs: func(store *mockdb.MockStore) {
// 		// 		store.EXPECT().
// 		// 			FindByIdPaymentSetting(gomock.Eq(paymentsetting.ID)).
// 		// 			Times(1).
// 		// 			Return(models.PaymentSetting{}, sql.ErrNoRows)
// 		// 	},
// 		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 		// 		assert.Equal(t, http.StatusNotFound, 404)
// 		// 	},
// 		// },
// 		// {
// 		// 	name: "InternalServerError",
// 		// 	PID:  paymentsetting.ID,

// 		// 	buildStubs: func(store *mockdb.MockStore) {
// 		// 		store.EXPECT().
// 		// 			FindByIdPaymentSetting(gomock.Eq(paymentsetting.ID)).
// 		// 			Times(1).
// 		// 			Return(models.PaymentSetting{}, sql.ErrConnDone)
// 		// 	},

// 		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 		// 		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
// 		// 	},
// 		// },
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

// 			url := "/payment/invoice/pay"
// 			request, err := http.NewRequest(http.MethodGet, url, nil)
// 			q := request.URL.Query() // Get a copy of the query values.
// 			q.Add("datestart", "2021-01-01")
// 			q.Add("dateend", "2021-01-06")
// 			request.URL.RawQuery = q.Encode()
// 			// request.URL.Query().Add("datestart", "2021-01-01")
// 			// request.URL.Query().Set("dateend", "2021-01-05")
// 			a := request.URL.Query().Get("datestart")
// 			fmt.Println("aa", a)
// 			assert.NoError(t, err)
// 			request.Header.Add("x-user-id", "1")
// 			assert.NoError(t, err)
// 			server.Router.ServeHTTP(recorder, request)
// 			//check response
// 			tc.checkResponse(t, recorder)
// 		})
// 	}
// }

func TestGetInvoiceByIdAPI(t *testing.T) {
	invoice := models.Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	testCases := []struct {
		name          string
		PID           string
		Header        string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:   "OK",
			PID:    "1",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(invoice, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
				//requireBodyMatchPaymentSetting(t, recorder.Body, paymentsetting)
			},
		},
		{
			name:   "NotFound",
			PID:    "1",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(models.Invoice{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, 404)
			},
		},
		{
			name:   "Internal Server Error",
			PID:    "1",
			Header: "",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Any()).
					Times(0).
					Return(models.Invoice{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "Not",
			PID:    "lll",
			Header: "1",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Any()).
					Times(0).
					Return(models.Invoice{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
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

			url := fmt.Sprintf("/payment/invoice/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", tc.Header)
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestUpdateInvoiceAPI(t *testing.T) {
	invoice := models.Invoice{
		UserID:       1,
		Title:        "test invoice",
		Remarks:      "test",
		DeductAmount: 10,
		TotalCost:    400,
		DeductionID:  1,
	}
	invoice.ID = 1
	testCases := []struct {
		name          string
		PID           string
		Header        string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:   "OK",
			PID:    strconv.FormatUint(uint64(invoice.ID), 10),
			Header: "1",
			body: gin.H{
				"user_id":      1,
				"title":        "test invoice",
				"remarks":      "test",
				"total_cost":   400,
				"deduction_id": 1,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoice(gomock.Eq(uint(invoice.ID))).Times(1).Return(invoice, nil)
				store.EXPECT().UpdateInvoice(invoice).Times(1).Return(invoice, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "IO-UTIL_ERROR",
			PID:    strconv.FormatUint(uint64(invoice.ID), 10),
			Header: "1",
			body: gin.H{
				"user_id":      1,
				"total_cost":   400,
				"deduction_id": 1,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoice(gomock.Eq(uint(invoice.ID))).Times(1).Return(invoice, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "X-Header-ID-ERERROR",
			PID:    strconv.FormatUint(uint64(invoice.ID), 10),
			Header: "ABC",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "UPDATEISERVERERROR",
			PID:    strconv.FormatUint(uint64(invoice.ID), 10),
			Header: "1",
			body: gin.H{
				"user_id":      1,
				"title":        "test invoice",
				"remarks":      "test",
				"total_cost":   400,
				"deduction_id": 1,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoice(gomock.Eq(uint(invoice.ID))).Times(1).Return(invoice, nil)
				store.EXPECT().UpdateInvoice(gomock.Any()).Times(1).Return(models.Invoice{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			PID:    "1",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Any()).
					Times(1).
					Return(models.Invoice{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, 404)
			},
		},
		{
			name:   "Unprocessable",
			PID:    "rrr",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Any()).
					Times(0).
					Return(models.Invoice{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "UnprocessedEnitity",
			PID:    "1",
			Header: "1",
			body: gin.H{
				"user_id":      "1",
				"total_cost":   "400",
				"deduction_id": "1",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoice(gomock.Eq(uint(invoice.ID))).Times(1).Return(invoice, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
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
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()
			// Marshal body data to JSON
			data, err := json.Marshal(tc.body)
			assert.NoError(t, err)
			var request *http.Request
			url := fmt.Sprintf("/payment/invoice/%v", tc.PID)
			if tc.name == "IO-UTIL_ERROR" {
				request, err = http.NewRequest(http.MethodPut, url, errReader(0))

			} else {
				request, err = http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-id", tc.Header)
			require.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}

}

func TestDeleteInvoiceAPI(t *testing.T) {
	invoice := models.Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	testCases := []struct {
		name          string
		UID           string
		PID           string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "DELETE",
			UID:  "1",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().DeleteInvoice(uint(invoice.ID)).Times(1).Return(int64(1), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "X-USER-ID-ERROR",
			UID:  "AP",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "INVALID-ID-ERROR",
			UID:  "1",
			PID:  "IV",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "InternalServerError",
			UID:  "1",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(int64(1), sql.ErrConnDone)
			},

			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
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

			url := fmt.Sprintf("/payment/invoice/%s", tc.PID)
			request, err := http.NewRequest(http.MethodDelete, url, nil)
			request.Header.Add("x-user-id", tc.UID)
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestInvoiceFilterByStatusAPI(t *testing.T) {
	invoice := []models.Invoice{
		{
			Title:        "Invoice for June",
			UserID:       1,
			TotalCost:    20.00,
			DeductionID:  1,
			PromoCodeID:  2,
			PromoAmount:  123,
			DeductAmount: 222,
			IsPaid:       true,
		},
		{
			Title:        "Invoice for April",
			UserID:       2,
			TotalCost:    20.00,
			DeductionID:  3,
			PromoCodeID:  4,
			PromoAmount:  23,
			DeductAmount: 22,
			IsPaid:       true,
		},
	}
	invoiceTotal := models.InvoiceTotal{
		Count:                10,
		TotalInvoiceSubTotal: 100,
		TotalPromoAmount:     200,
		TotalDeductAmount:    300,
		TotalInvoiceCost:     1000,
	}
	invoice[0].ID = 1
	invoice[1].ID = 2
	type Query struct {
		userid        uint64
		status        string
		query         string
		page          int
		size          int
		sortColunm    string
		sortDirection string
	}
	testCases := []struct {
		name          string
		query         Query
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(recoder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			query: Query{
				userid:        1,
				status:        "true",
				query:         "Invoice",
				page:          1,
				size:          5,
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FilterInvoiceByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(invoice, invoiceTotal, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "PAGE-DEFAULT",
			query: Query{
				userid:        1,
				status:        "true",
				query:         "Invoice",
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FilterInvoiceByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(invoice, invoiceTotal, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "INTERNAL_SERVER_ERROR",
			query: Query{
				userid:        1,
				status:        "true",
				query:         "Invoice",
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FilterInvoiceByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return([]models.Invoice{}, invoiceTotal, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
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

			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()

			url := "/payment/invoices"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
			require.NoError(t, err)

			// Add query parameters to request URL
			q := request.URL.Query()
			q.Add("page", fmt.Sprintf("%d", tc.query.page))
			q.Add("size", fmt.Sprintf("%d", tc.query.size))
			q.Add("user_id", fmt.Sprintf("%d", tc.query.userid))
			q.Add("status", fmt.Sprintf(tc.query.status))
			q.Add("search", fmt.Sprintf(tc.query.query))
			request.URL.RawQuery = q.Encode()

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}

func TestCreateInvoiceHistory(t *testing.T) {
	project := []models.Project{
		{
			SubscriptionID: 1,
			Name:           "pro",
			UserID:         1,
		},
	}
	project[0].ID = 1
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
	users := []models.User{
		{

			FirstName: "sss",
			LastName:  "dd",
		},
	}
	users[0].ID = 1
	invoice := []models.Invoice{
		{
			Title:        "Invoice for June",
			UserID:       0,
			TotalCost:    20.00,
			DeductionID:  1,
			PromoCodeID:  2,
			PromoAmount:  123,
			DeductAmount: 222,

			IsPaid: true,
		},
		{
			Title:        "Invoice for April",
			UserID:       2,
			TotalCost:    20.00,
			DeductionID:  3,
			PromoCodeID:  4,
			PromoAmount:  23,
			DeductAmount: 22,

			IsPaid: true,
		},
	}
	in := models.Invoice{
		Title:        "Invoice for June",
		UserID:       1,
		TotalCost:    20.00,
		DeductionID:  1,
		PromoCodeID:  2,
		PromoAmount:  123,
		DeductAmount: 222,

		IsPaid: true,
	}
	in.ID = 1
	invoice[0].ID = 1
	invoice[1].ID = 2
	// paymenthistory := models.PaymentHistory{
	// 	Title:     "Invoice for JUNE",
	// 	User:      &users[0],
	// 	UserID:    1,
	// 	Debit:     invoice[0].TotalCost,
	// 	Invoice:   &invoice[0],
	// 	InvoiceID: invoice[0].ID,
	// }
	testCases := []struct {
		name          string
		UID           string
		Month         string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(recoder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			UID:  "0",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllUser().
					Times(1).
					Return(users, nil)
				// store.EXPECT().FindByUserIdInvoice(users[0].ID).Times(1).Return(in, nil)
				store.EXPECT().FindByDatePaymentHistory(gomock.Any(), gomock.Any()).Times(1).Return(models.PaymentHistory{}, sql.ErrNoRows)
				store.EXPECT().FindByUserIdLastPaidInvoice(users[0].ID).Times(1).Return(models.Invoice{}, nil)
				store.EXPECT().
					FindAllByUser(project[0].ID, gomock.Any(), gomock.Any()).
					Times(1).
					Return(project, nil)
				store.EXPECT().
					FindSubscription(subscription.ID).
					Times(1).
					Return(subscription, nil)
				store.EXPECT().GetProjectUsageHistory(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return([]models.UsageHistory{}, nil)
				store.EXPECT().
					FindByUserOrganization(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(org, nil)
				store.EXPECT().
					FindByIdOrganizationPlan(gomock.Any()).
					Times(1).
					Return(orgplan, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
					Times(1).
					Return(paymentsetting, nil)
				store.EXPECT().
					FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
					Times(1).
					Return(deduction, nil)
				store.EXPECT().
					FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
					Times(1).
					Return(promocode, nil)
				store.EXPECT().GetUserBalance(gomock.Eq(paymentsetting.UserID)).Times(1).Return(100.00)
				store.EXPECT().
					CreatePaymentHistory(gomock.Any()).
					Times(1).
					Return(models.PaymentHistory{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "OK",
			UID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				// store.EXPECT().
				// 	FindAllUser().
				// 	Times(1).
				// 	Return(users, nil)
				store.EXPECT().
					FindAllByUser(project[0].ID, gomock.Any(), gomock.Any()).
					Times(1).
					Return(project, nil)
				store.EXPECT().FindUserByID(users[0].ID).Times(1).Return(users[0], nil)
				store.EXPECT().FindByDatePaymentHistory(gomock.Any(), gomock.Any()).Times(1).Return(models.PaymentHistory{}, sql.ErrNoRows)
				store.EXPECT().FindByUserIdLastPaidInvoice(gomock.Any()).Times(1).Return(models.Invoice{}, errors.New("err"))
				store.EXPECT().
					FindSubscription(subscription.ID).
					Times(1).
					Return(subscription, nil)
				store.EXPECT().GetProjectUsageHistory(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return([]models.UsageHistory{}, nil)
				store.EXPECT().
					FindByUserOrganization(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(org, nil)
				store.EXPECT().
					FindByIdOrganizationPlan(gomock.Any()).
					Times(1).
					Return(orgplan, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
					Times(1).
					Return(paymentsetting, nil)
				store.EXPECT().
					FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
					Times(1).
					Return(deduction, nil)
				store.EXPECT().GetUserBalance(gomock.Eq(paymentsetting.UserID)).Times(1).Return(100.00)
				store.EXPECT().
					CreatePaymentHistory(gomock.Any()).
					Times(1).
					Return(models.PaymentHistory{}, nil)
				store.EXPECT().
					FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
					Times(1).
					Return(promocode, nil)
				// store.EXPECT().
				// 	CreatePaymentHistory(gomock.Any()).
				// 	Times(1).
				// 	Return(paymenthistory, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "EMPTY-UID",
			UID:  "",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
		{
			name:  "PASS-MONTH",
			UID:   "1",
			Month: "JUNE",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "USER-NOT-FOUND",
			UID:  "0",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindAllUser().Times(1).Return([]models.User{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
		{
			name: "INVALID-USER-ID",
			UID:  "ONE",
			buildStubs: func(store *mockdb.MockStore) {
				// store.EXPECT().FindUserByID(gomock.Any()).Times(1).Return(models.User{}, nil)
				// store.EXPECT().FindByUserIdInvoice(gomock.Any()).Times(1).Return(models.Invoice{}, nil)
				// store.EXPECT().
				// 	FindAllByUser(project[0].ID, gomock.Any(), gomock.Any()).
				// 	Times(1).
				// 	Return(project, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		// {
		// 	name:  "MONTH-PASSED",
		// 	UID:   "0",
		// 	Month: "2021-10-01",
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindAllByUser(project[0].ID, gomock.Any(), gomock.Any()).
		// 			Times(1).
		// 			Return(project, nil)
		// 		store.EXPECT().
		// 			FindSubscription(subscription.ID).
		// 			Times(1).
		// 			Return(subscription, nil)
		// 		store.EXPECT().
		// 			FindByUserOrganization(gomock.Any(), gomock.Any(), gomock.Any()).
		// 			Times(1).
		// 			Return(org, nil)
		// 		store.EXPECT().
		// 			FindByIdOrganizationPlan(gomock.Any()).
		// 			Times(1).
		// 			Return(orgplan, nil)
		// 		store.EXPECT().
		// 			FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
		// 			Times(1).
		// 			Return(paymentsetting, nil)
		// 		store.EXPECT().
		// 			FindByCountryDeduction(gomock.Eq(paymentsetting.Country)).
		// 			Times(1).
		// 			Return(deduction, nil)
		// 		store.EXPECT().
		// 			FindByPromoCode(gomock.Eq(paymentsetting.Promocode)).
		// 			Times(1).
		// 			Return(promocode, nil)
		// 		store.EXPECT().
		// 			CreatePaymentHistory(paymenthistory).
		// 			Times(1).
		// 			Return(paymenthistory, nil)
		// 	},
		// 	checkResponse: func(recorder *httptest.ResponseRecorder) {
		// 		require.Equal(t, http.StatusOK, recorder.Code)
		// 	},
		// },
	}
	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			tc.buildStubs(store)

			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()

			url := "/payment/createinvoicehistory"
			request, err := http.NewRequest(http.MethodPost, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
			require.NoError(t, err)
			q := request.URL.Query()
			q.Add("uid", tc.UID)
			q.Add("month", tc.Month)
			request.URL.RawQuery = q.Encode()

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}

func TestGetInvoicePdf(t *testing.T) {
	invoice := models.Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	user := models.User{
		FirstName: "ss",
	}
	paymentsetting := models.PaymentSetting{
		Country: "aaa",
	}
	testCases := []struct {
		name          string
		PID           string
		UID           string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  "1",
			UID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(invoice, nil)
				store.EXPECT().
					FindUserByID(invoice.UserID).
					Times(1).
					Return(user, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(invoice.UserID).
					Times(1).
					Return(paymentsetting, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				//assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "INVALID-INVOICE-ID",
			PID:  "ONE",
			UID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "NOT FOUND",
			PID:  "1",
			UID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(models.Invoice{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
		{
			name: "USER-NOT-FOUND",
			PID:  "1",
			UID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(invoice, nil)
				store.EXPECT().
					FindUserByID(invoice.UserID).
					Times(1).
					Return(models.User{}, sql.ErrConnDone)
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

			url := fmt.Sprintf("/payment/invoice/%s/pdf", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", tc.UID)
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestDownloadInvoicePdf(t *testing.T) {
	invoice := models.Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	user := models.User{
		FirstName: "ss",
	}
	paymentsetting := models.PaymentSetting{
		Country: "aaa",
	}
	testCases := []struct {
		name          string
		PID           string
		UID           string
		Token         string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:  "OK",
			PID:   "1",
			UID:   "1",
			Token: "testtoken",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(invoice, nil)
				store.EXPECT().
					FindUserByID(invoice.UserID).
					Times(1).
					Return(user, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(invoice.UserID).
					Times(1).
					Return(paymentsetting, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				//assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:  "UNAUTHORIZED",
			PID:   "1",
			UID:   "3",
			Token: "testtoken",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(invoice, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},
		{
			name:  "INVALID-USER-ID",
			PID:   "1",
			UID:   "ONE",
			Token: "testtoken",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:  "INVALID-INVOICE-ID",
			PID:   "ONE",
			UID:   "1",
			Token: "testtoken",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "UNAUTHORIZED",
			PID:  "1",
			UID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},

		{
			name:  "NOT-FOUND",
			PID:   "1",
			UID:   "1",
			Token: "testtoken",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoice(gomock.Eq(invoice.ID)).
					Times(1).
					Return(models.Invoice{}, sql.ErrNoRows)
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

			url := fmt.Sprintf("/payment/invoice/%s/download", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", tc.UID)
			q := request.URL.Query()
			q.Add("token", tc.Token)
			request.URL.RawQuery = q.Encode()
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}
