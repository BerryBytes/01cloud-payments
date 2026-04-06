package controllers

import (
	mockdb "github.com/BerryBytes/01cloud-payments/internal/controllers/mock"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestGetByIDPaymentHistoryAPI(t *testing.T) {
	paymenthistories := []models.PaymentHistory{
		{
			Title:         "Invoice for June",
			UserID:        1,
			Credit:        500,
			Debit:         500,
			Balance:       0,
			TransactionID: 1,
			InvoiceID:     1,
		},
		{
			Title:         "Invoice for July",
			UserID:        1,
			Credit:        500,
			Debit:         500,
			Balance:       0,
			TransactionID: 101,
			InvoiceID:     101,
		},
	}
	type Query struct {
		page uint
		size uint
	}
	testCases := []struct {
		name          string
		Header        string
		query         Query
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:   "OK",
			Header: "1",
			query: Query{
				page: 1,
				size: 20,
			},
			buildStubs: func(store *mockdb.MockStore) {
				var count int64 = 2
				store.EXPECT().
					FindByUserIDPaymentHistory(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(paymenthistories, count, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			Header: "",
			query: Query{
				page: 1,
				size: 20,
			},
			buildStubs: func(store *mockdb.MockStore) {
				var count int64 = 0
				store.EXPECT().
					FindByUserIDPaymentHistory(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0).
					Return([]models.PaymentHistory{}, count, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		// {
		// 	name: "NotFound",
		// 	//PID:  paymenthistory.ID,
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByUserIDPaymentHistory(gomock.Eq(paymenthistory.UserID)).
		// 			Times(1).
		// 			Return(&models.PaymentHistory{}, sql.ErrNoRows)
		// 	},
		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
		// 		assert.Equal(t, http.StatusNotFound, 404)
		// 	},
		// },
		// {
		// 	name: "InternalServerError",
		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByUserIDPaymentHistory(gomock.Any()).
		// 			Times(1).
		// 			Return([]models.PaymentHistory{}, sql.ErrConnDone)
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

			url := "/payment/paymenthistory"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", tc.Header)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}
