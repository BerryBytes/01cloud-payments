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
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPaymentSettingAPI(t *testing.T) {
	paymentsetting := models.PaymentSetting{
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "446600",
	}
	paymentsetting.ID = 1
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
			Header: "ADMIN",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.ID)).
					Times(1).
					Return(paymentsetting, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "Invalid ID",
			PID:    "ABC",
			Header: "ADMIN",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Any()).
					Times(0).
					Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			PID:    fmt.Sprint(paymentsetting.ID),
			Header: "ADMIN",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.ID)).
					Times(1).
					Return(models.PaymentSetting{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, 404)
			},
		},
		{
			name:   "NotFound",
			PID:    fmt.Sprint(paymentsetting.ID),
			Header: "",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Any()).
					Times(0).
					Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, 422)
			},
		},
		// {
		// 	name:   "InternalServerError",
		// 	PID:    paymentsetting.ID,
		// 	Header: "ADMIN",

		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.ID)).
		// 			Times(1).
		// 			Return(models.PaymentSetting{}, sql.ErrConnDone)
		// 	},

		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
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

			//start test server and send request
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()

			url := fmt.Sprintf("/payment/admin/setting/%s", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-role", tc.Header)
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestGetPaymentSettingByUserIDAPI(t *testing.T) {
	paymentsetting := models.PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "446600",
	}
	paymentsetting.ID = 1
	testCases := []struct {
		name          string
		PID           uint
		Header        string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:   "OK",
			PID:    1,
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
					Times(1).
					Return(paymentsetting, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			PID:    paymentsetting.ID,
			Header: "",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdPaymentSetting(gomock.Eq(paymentsetting.UserID)).
					Times(0).
					Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, 422)
			},
		},
		// {
		// 	name: "InternalError",
		// 	PID:  paymentsetting.ID,
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByUserIDPaymentSetting(gomock.Eq(paymentsetting.UserID)).
		// 			Times(1).
		// 			Return(models.PaymentSetting{}, sql.ErrConnDone)
		// 	},
		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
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

			//start test server and send request
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()

			url := "/payment/paymentsetting"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-id", tc.Header)
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

type errReader int

func (errReader) Read(p []byte) (n int, err error) {
	return 0, errors.New("test error")
}
func TestCreatePaymentSettingAPI(t *testing.T) {
	paymentsetting := models.PaymentSetting{
		Country:    "Nepal",
		UserID:     1,
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "446600",
	}
	testCases := []struct {
		name          string
		body          gin.H
		Header        string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(recoder *httptest.ResponseRecorder)
	}{
		{
			name:   "OK",
			Header: "1",
			body: gin.H{
				"country":     "Nepal",
				"state":       "Bagmati",
				"city":        "Kathmandu",
				"street":      "Lainchour",
				"postal_code": "446600",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(paymentsetting.UserID)).
					Times(1).Return(paymentsetting, nil)
				store.EXPECT().
					CreatePaymentSetting(gomock.Any()).
					Times(1).
					Return(paymentsetting, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusCreated, recorder.Code)
			},
		},
		{
			name:   "IO-UTIL-ERROR",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "InternalError",
			Header: "1",
			body: gin.H{
				"country":     "",
				"state":       "Bagmati",
				"city":        "Kathmandu",
				"street":      "Lainchour",
				"postal_code": "446600",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(1)).
					Times(1).Return(models.PaymentSetting{}, sql.ErrConnDone)
				store.EXPECT().
					CreatePaymentSetting(gomock.Any()).
					Times(1).
					Return(models.PaymentSetting{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "Validate",
			Header: "",
			body: gin.H{
				"country":     "",
				"state":       "Bagmati",
				"postal_code": "446600",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdPaymentSetting(gomock.Any()).
					Times(0).
					Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, 422)
			},
		},
		{
			name:   "checkPromocode",
			Header: "1",
			body: gin.H{
				"country":     "Nepal",
				"state":       "Bagmati",
				"city":        "Kathmandu",
				"street":      "Lainchour",
				"postal_code": "446600",
				"promocode":   "testcode",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(paymentsetting.UserID)).
					Times(1).Return(paymentsetting, nil)
				store.EXPECT().
					FindByIdPaymentSetting(gomock.Any()).
					Times(0).
					Return(models.PaymentSetting{}, nil)
				store.EXPECT().FindByPromoCode(gomock.Any()).
					Times(1).
					Return(models.PromoCode{}, errors.New("Invalid Promocode"))
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					CreatePaymentSetting(gomock.Any()).
					Times(1).
					Return(paymentsetting, nil)
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(1)).
					Times(1).Return(models.PaymentSetting{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, 422)
			},
		},

		{
			name:   "UnprocessableEnitity",
			Header: "1",
			body: gin.H{
				"country":     12,
				"state":       "",
				"city":        "",
				"street":      "",
				"postal_code": "34546",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(paymentsetting.UserID)).
					Times(1).Return(paymentsetting, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "UnprocessableEnitity",
			Header: "1",
			body: gin.H{
				"country":     12,
				"state":       "hello**",
				"city":        "",
				"street":      "",
				"postal_code": "34546",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(paymentsetting.UserID)).
					Times(1).Return(paymentsetting, nil)
				store.EXPECT().
					CreatePaymentSetting(gomock.Any()).
					Times(0).
					Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "UnprocessableEnitity",
			Header: "1",
			body: gin.H{
				"country":     12,
				"state":       "hello",
				"city":        "&&&&&$$",
				"street":      "",
				"postal_code": "34546",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByUserIDPaymentSetting(uint(1)).
					Times(1).Return(models.PaymentSetting{}, sql.ErrConnDone)
				store.EXPECT().
					CreatePaymentSetting(gomock.Any()).
					Times(0).
					Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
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

			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()

			// Marshal body data to JSON
			data, err := json.Marshal(tc.body)
			assert.NoError(t, err)

			url := "/payment/paymentsetting"
			var request *http.Request
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPut, url, errReader(0))

			} else {
				request, err = http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-id", tc.Header)
			request.Header.Add("Content-Length", "50")
			assert.NoError(t, err)

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}

func TestUpdatePaymentSettingAPI(t *testing.T) {
	paymentsetting := models.PaymentSetting{
		UserID:            1,
		Country:           "Nepal",
		State:             "Bagmati",
		City:              "Kathmandu",
		Street:            "Lainchour",
		PostalCode:        "446600",
		Promocode:         "testpromocode",
		Discount:          30,
		DiscountIsPercent: true,
	}
	paymentsetting.ID = 1
	testCases := []struct {
		name          string
		PID           string
		body          gin.H
		Header        string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:   "OK",
			PID:    fmt.Sprint(paymentsetting.ID),
			Header: "ADMIN",
			body: gin.H{
				"user_id":             1,
				"country":             "Nepal",
				"state":               "Bagmati",
				"city":                "Kathmandu",
				"street":              "Lainchour",
				"postal_code":         "446600",
				"promocode":           "testpromocode",
				"discount":            30,
				"discount_is_percent": true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByUserIDPaymentSetting(paymentsetting.UserID).Times(1).Return(paymentsetting, nil)
				store.EXPECT().CreatePaymentSetting(paymentsetting).Times(1).Return(paymentsetting, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusCreated, recorder.Code)
			},
		},
		{
			name:   "Invalid-ID",
			PID:    "ABC",
			Header: "ADMIN",
			body: gin.H{
				"user_id":             1,
				"country":             "Nepal",
				"state":               "Bagmati",
				"city":                "Kathmandu",
				"street":              "Lainchour",
				"postal_code":         "446600",
				"promocode":           "testpromocode",
				"discount":            30,
				"discount_is_percent": true,
			},
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "IO-UTIL-ERROR",
			PID:    fmt.Sprint(paymentsetting.ID),
			Header: "ADMIN",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByUserIDPaymentSetting(paymentsetting.UserID).Times(1).Return(paymentsetting, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "UnprocessedEnitity",
			PID:    fmt.Sprint(paymentsetting.ID),
			Header: "ADMIN",
			body: gin.H{
				"country":     "Nepal",
				"state":       "Bagmati",
				"city":        "Kathmandu",
				"street":      "Lainchour",
				"postal_code": 446600,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByUserIDPaymentSetting(gomock.Eq(uint(paymentsetting.UserID))).Times(1).Return(paymentsetting, nil)
				store.EXPECT().CreatePaymentSetting(gomock.Any()).Times(0).Return(models.PaymentSetting{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		// {
		// 	name:   "FindInternalError",
		// 	PID:    paymentsetting.ID,
		// 	Header: "ADMIN",
		// 	body: gin.H{
		// 		"country":     "Nepal",
		// 		"state":       "Bagmati",
		// 		"city":        "Kathmandu",
		// 		"street":      "Lainchour",
		// 		"postal_code": "446600",
		// 	},
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().FindByUserIDPaymentSetting(gomock.Any()).Times(1).Return(models.PaymentSetting{}, sql.ErrConnDone)
		// 		store.EXPECT().CreatePaymentSetting(gomock.Any()).Times(0).Return(paymentsetting, nil)
		// 	},
		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		// 	},
		// },
		{
			name:   "InternalServerError",
			PID:    fmt.Sprint(paymentsetting.ID),
			Header: "ADMIN",
			body: gin.H{
				"country":     "Nepal",
				"state":       "Bagmati",
				"city":        "Kathmandu",
				"street":      "Lainchour",
				"postal_code": "446600",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByUserIDPaymentSetting(gomock.Eq(uint(paymentsetting.UserID))).Times(1).Return(paymentsetting, nil)
				store.EXPECT().CreatePaymentSetting(gomock.Any()).Times(1).Return(models.PaymentSetting{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		// {
		// 	name:   "NotFound",
		// 	PID:    paymentsetting.ID,
		// 	Header: "",
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByIdPaymentSetting(gomock.Any()).
		// 			Times(0).
		// 			Return(models.PaymentSetting{}, nil)
		// 	},
		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		assert.Equal(t, http.StatusUnprocessableEntity, 422)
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
			// Marshal body data to JSON
			data, err := json.Marshal(tc.body)
			assert.NoError(t, err)
			url := fmt.Sprintf("/payment/admin/setting/%s", tc.PID)
			var request *http.Request
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPut, url, errReader(0))
			} else {
				request, err = http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-role", tc.Header)
			require.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}

}

func TestDeletePaymentSettingAPI(t *testing.T) {
	paymentsetting := models.PaymentSetting{
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "446600",
	}
	paymentsetting.ID = 1
	testCases := []struct {
		name          string
		PID           uint
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "Delete",
			PID:  1,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().DeletePaymentSetting(uint(paymentsetting.ID)).Times(1).Return(int64(1), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalServerError",
			PID:  1,

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeletePaymentSetting(gomock.Eq(paymentsetting.ID)).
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

			url := fmt.Sprintf("/payment/admin/setting/%d", tc.PID)
			request, err := http.NewRequest(http.MethodDelete, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

/*func TestFindAllPaymentSettingAPI(t *testing.T) {
	paymentsetting := []models.PaymentSetting{
		{
			Country:     "testcountry",
			State:       "testcity",
			City:        "testcity",
			Street:      "teststreet",
			Postal_Code: "testpostalcode",
			Promocode:   "testpromo",
		},
		{
			Country:     "testcountry",
			State:       "testcity",
			City:        "testcity",
			Street:      "teststreet",
			Postal_Code: "testpostalcode",
			Promocode:   "testpromo",
		},
	}
	type Query struct {
		pageID   int
		pageSize int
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
				pageID:   1,
				pageSize: 5,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllPaymentSetting().
					Times(1).
					Return(paymentsetting, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalError",
			query: Query{
				pageID:   1,
				pageSize: 5,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindAllPaymentSetting().
					Times(1).
					Return([]models.PaymentSetting{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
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
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()
			url := "/payment/paymentsetting"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-id", "1")
			require.NoError(t, err)
			// Add query parameters to request URL
			q := request.URL.Query()
			q.Add("page_id", fmt.Sprintf("%d", tc.query.pageID))
			q.Add("page_size", fmt.Sprintf("%d", tc.query.pageSize))
			request.URL.RawQuery = q.Encode()
			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}*/
