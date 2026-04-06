package controllers

import (
	"database/sql"
	"fmt"
	mockdb "github.com/BerryBytes/01cloud-payments/internal/controllers/mock"
	"github.com/BerryBytes/01cloud-payments/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactionFilterByStatusAPI(t *testing.T) {
	transaction := []models.Transaction{
		{
			Title:       "Invoice for June",
			UserID:      1,
			Amount:      20.00,
			GatewayID:   2,
			RefrenceID:  "ABC123",
			PaymentMode: "cc",
			PayLoad:     "data&data&data",
			Status:      "success",
		},
		{
			Title:       "Invoice for April",
			UserID:      1,
			Amount:      30.00,
			GatewayID:   1,
			RefrenceID:  "ABC189",
			PaymentMode: "cc",
			PayLoad:     "data&data&abc",
			Status:      "failed",
		},
	}
	transactionTotal := models.TransactionTotal{
		Count:              2,
		TotalSuccessAmount: 2000,
	}
	transaction[0].ID = 1
	transaction[1].ID = 2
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
				status:        "success",
				query:         "test",
				page:          1,
				size:          5,
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FilterTransactionByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(transaction, transactionTotal, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalError",
			query: Query{
				status: "success",
				query:  "test",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FilterTransactionByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return([]models.Transaction{}, transactionTotal, sql.ErrConnDone)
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

			url := "/payment/transaction"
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

// func TestGetTransactionByIdAPI(t *testing.T) {
// 	transaction := models.Transaction{
// 		UserID:      1,
// 		Title:       "Invoice for test",
// 		InvoiceID:   1,
// 		GatewayID:   1,
// 		RefrenceID:  "test123",
// 		PaymentMode: "cash",
// 		PayLoad:     "abc,bcd.test",
// 		Amount:      100,
// 		Status:      "success",
// 	}
// 	transaction.ID = 1
// 	testCases := []struct {
// 		name          string
// 		PID           string
// 		Header        string
// 		buildStubs    func(store *mockdb.MockStore)
// 		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
// 	}{
// 		{
// 			name:   "OK",
// 			PID:    "1",
// 			Header: "1",
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					FindByIdTransaction(gomock.Eq(transaction.ID)).
// 					Times(1).
// 					Return(transaction, nil)
// 			},
// 			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 				assert.Equal(t, http.StatusOK, recorder.Code)
// 			},
// 		},
// 		// {
// 		// 	name:   "NotFound",
// 		// 	PID:    strconv.FormatUint(uint64(transaction.ID), 10),
// 		// 	Header: "1",
// 		// 	buildStubs: func(store *mockdb.MockStore) {
// 		// 		store.EXPECT().
// 		// 			FindByIdTransaction(gomock.Eq(transaction.ID)).
// 		// 			Times(1).
// 		// 			Return(models.PaymentThreshold{}, sql.ErrNoRows)
// 		// 	},
// 		// 	checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
// 		// 		assert.Equal(t, http.StatusNotFound, recorder.Code)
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

// 			url := fmt.Sprintf("/payment/transaction/%s", tc.PID)
// 			request, err := http.NewRequest(http.MethodGet, url, nil)
// 			assert.NoError(t, err)
// 			request.Header.Add("x-user-id", tc.Header)
// 			assert.NoError(t, err)
// 			server.Router.ServeHTTP(recorder, request)
// 			//check response
// 			tc.checkResponse(t, recorder)
// 		})
// 	}
// }
