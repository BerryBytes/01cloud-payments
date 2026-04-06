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
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetInvoiceitemsAPI(t *testing.T) {
	invoiceitems := models.InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	invoiceitems.ID = 1
	testCases := []struct {
		name          string
		PID           string
		Header        http.Header
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoiceItems(gomock.Eq(invoiceitems.ID)).
					Times(1).
					Return(invoiceitems, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "NotFound",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoiceItems(gomock.Eq(invoiceitems.ID)).
					Times(1).
					Return(models.InvoiceItems{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, 404)
			},
		},
		{
			name: "NotFound",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoiceItems(gomock.Any()).
					Times(0).
					Return(models.InvoiceItems{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		// {
		// 	name: "InternalServerError",
		// 	PID:  invoiceitems.ID,

		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByIdInvoiceItems(gomock.Eq(invoiceitems.ID)).
		// 			Times(1).
		// 			Return(models.InvoiceItems{}, sql.ErrConnDone)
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

			url := fmt.Sprintf("/payment/invoiceitems/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")
			assert.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestGetInvoiceitemsByInvoiceIDAPI(t *testing.T) {
	invoiceitems := []models.InvoiceItems{
		{
			InvoiceID:  1,
			Particular: "proj",
			Rate:       10,
			Days:       4,
			Total:      200,
		},
	}
	invoiceitems[0].ID = 1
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
					FindByInvoiceIdInvoiceItems(gomock.Any(), gomock.Any()).
					Times(1).
					Return(invoiceitems, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			PID:    "1",
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByInvoiceIdInvoiceItems(gomock.Any(), gomock.Any()).
					Times(1).
					Return([]models.InvoiceItems{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, 404)
			},
		},
		{
			name:   "NotFound",
			PID:    "rrr",
			Header: "1",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByInvoiceIdInvoiceItems(gomock.Any(), gomock.Any()).
					Times(0).
					Return([]models.InvoiceItems{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "NotFound",
			PID:    "1",
			Header: "",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByInvoiceIdInvoiceItems(gomock.Any(), gomock.Any()).
					Times(0).
					Return([]models.InvoiceItems{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		// {
		// 	name: "InternalServerError",
		// 	PID:  invoiceitems.ID,

		// 	buildStubs: func(store *mockdb.MockStore) {
		// 		store.EXPECT().
		// 			FindByIdInvoiceItems(gomock.Eq(invoiceitems.ID)).
		// 			Times(1).
		// 			Return(models.InvoiceItems{}, sql.ErrConnDone)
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

			url := fmt.Sprintf("/payment/invoiceitems/invoice/%v", tc.PID)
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

func TestFindAllInvoiceItemsAPI(t *testing.T) {
	invoiceitems := []models.InvoiceItems{
		{
			InvoiceID:  1,
			Particular: "proj",
			Rate:       10,
			Days:       4,
			Total:      200,
		},
		{
			InvoiceID:  2,
			Particular: "proj2",
			Rate:       100,
			Days:       4,
			Total:      290,
		},
	}
	invoiceitems[0].ID = 1
	invoiceitems[1].ID = 2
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
					FindAllInvoiceItems().
					Times(1).
					Return(invoiceitems, nil)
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
					FindAllInvoiceItems().
					Times(1).
					Return([]models.InvoiceItems{}, sql.ErrConnDone)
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

			url := "/payment/invoiceitems"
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
}

func TestUpdateInvoiceItemsAPI(t *testing.T) {
	invoiceitems := models.InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	invoiceitems.ID = 1
	testCases := []struct {
		name          string
		PID           string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  strconv.FormatUint(uint64(invoiceitems.ID), 10),
			body: gin.H{
				"invoice_id": 1,
				"particular": "proj",
				"rate":       10,
				"days":       4,
				"total":      200,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoiceItems(gomock.Eq(uint(invoiceitems.ID))).Times(1).Return(invoiceitems, nil)
				store.EXPECT().UpdateInvoiceItems(invoiceitems).Times(1).Return(invoiceitems, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "IO-UTIL-ERROR",
			PID:  strconv.FormatUint(uint64(invoiceitems.ID), 10),
			body: gin.H{
				"invoice_id": 1,
				"particular": "proj",
				"rate":       10,
				"days":       4,
				"total":      200,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoiceItems(gomock.Eq(uint(invoiceitems.ID))).Times(1).Return(invoiceitems, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "NotFound",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdInvoiceItems(gomock.Any()).
					Times(0).
					Return(models.InvoiceItems{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "UnprocessedEnitity",
			PID:  strconv.FormatUint(uint64(invoiceitems.ID), 10),
			body: gin.H{
				"invoice_id": "345",
				"particular": "",
				"rate":       16,
				"days":       14,
				"total":      250,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoiceItems(gomock.Eq(uint(invoiceitems.ID))).Times(1).Return(invoiceitems, nil)
				store.EXPECT().UpdateInvoiceItems(gomock.Any()).Times(0).Return(models.InvoiceItems{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "FindInternalError",
			PID:  strconv.FormatUint(uint64(invoiceitems.ID), 10),
			body: gin.H{
				"invoice_id": 1,
				"particular": "proj",
				"rate":       10,
				"days":       4,
				"total":      200,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoiceItems(gomock.Any()).Times(1).Return(models.InvoiceItems{}, sql.ErrConnDone)
				store.EXPECT().UpdateInvoiceItems(gomock.Any()).Times(0).Return(invoiceitems, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
		{
			name: "InternalServerError",
			PID:  strconv.FormatUint(uint64(invoiceitems.ID), 10),
			body: gin.H{
				"title":      "test",
				"code":       1234,
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdInvoiceItems(gomock.Eq(uint(invoiceitems.ID))).Times(1).Return(invoiceitems, nil)
				store.EXPECT().UpdateInvoiceItems(gomock.Any()).Times(1).Return(models.InvoiceItems{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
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
			// Marshal body data to JSON
			data, err := json.Marshal(tc.body)
			assert.NoError(t, err)
			var request *http.Request
			url := fmt.Sprintf("/payment/invoiceitems/%v", tc.PID)
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPut, url, errReader(0))
			} else {
				request, err = http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-id", "1")
			require.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}

}

func TestDeleteInvoiceItemsAPI(t *testing.T) {
	invoiceitems := models.InvoiceItems{
		InvoiceID:  1,
		Particular: "proj",
		Rate:       10,
		Days:       4,
		Total:      200,
	}
	invoiceitems.ID = 1
	testCases := []struct {
		name          string
		PID           string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().DeleteInvoiceItems(uint(invoiceitems.ID)).Times(1).Return(int64(1), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalError",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteInvoiceItems(gomock.Any()).
					Times(1).
					Return(int64(0), sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "NotFound",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteInvoiceItems(gomock.Any()).
					Times(0).
					Return(int64(0), nil)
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

			url := fmt.Sprintf("/payment/invoiceitems/%v", tc.PID)
			request, err := http.NewRequest(http.MethodDelete, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}
