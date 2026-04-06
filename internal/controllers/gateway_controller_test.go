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

func TestFindAllGatewayAPI(t *testing.T) {
	gateway := []models.Gateway{
		{
			Name:        "aapa",
			Description: "taaqTqK38Y",
			InitUrl:     "https://secure.payu.in.dd",
			SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
			FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
			Active:      true,
		},
		{
			Name:        "saapa",
			Description: "qK38Y",
			InitUrl:     "https://secure.payu.in.dd",
			SuccessUrl:  "https://api.test.01cloud.dev/payment/paypal/successs",
			FailureUrl:  "https://api.test.01cloud.dev/payment/paypal/failures",
			Active:      true,
		},
	}
	gateway[0].ID = 1
	gateway[1].ID = 2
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
					FindAllGateway().
					Times(1).
					Return(gateway, nil)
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
					FindAllGateway().
					Times(1).
					Return([]models.Gateway{}, sql.ErrConnDone)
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

			url := "/payment/gateway-all"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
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

func TestFindActiveGatewayAPI(t *testing.T) {
	gateway := []models.Gateway{
		{
			Name:        "aapa",
			Description: "taaqTqK38Y",
			InitUrl:     "https://secure.payu.in.dd",
			SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
			FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
			Active:      true,
		},
		{
			Name:        "saapa",
			Description: "qK38Y",
			InitUrl:     "https://secure.payu.in.dd",
			SuccessUrl:  "https://api.test.01cloud.dev/payment/paypal/successs",
			FailureUrl:  "https://api.test.01cloud.dev/payment/paypal/failures",
			Active:      true,
		},
	}
	gateway[0].ID = 1
	gateway[1].ID = 2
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
					FindActiveGateway().
					Times(1).
					Return(gateway, nil)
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
					FindActiveGateway().
					Times(1).
					Return([]models.Gateway{}, sql.ErrConnDone)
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

			url := "/payment/gateway"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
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

func TestCreateGatewayAPI(t *testing.T) {
	testCases := []struct {
		name          string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(recoder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			body: gin.H{
				"name":        "aapa",
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				gateway := models.Gateway{
					Name:        "aapa",
					Description: "taaqTqK38Y",
					InitUrl:     "https://secure.payu.in.dd",
					SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
					FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
					Active:      true,
				}
				store.EXPECT().
					CreateGateway(gomock.Any()).
					Times(1).
					Return(gateway, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusCreated, recorder.Code)
			},
		},
		{
			name: "IO-UTIL-ERROR",
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "InternalError",
			body: gin.H{
				"name":        "",
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					CreateGateway(gomock.Any()).
					Times(1).
					Return(models.Gateway{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "UnprocessableEnitity",
			body: gin.H{
				"name":        34,
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					CreateGateway(gomock.Any()).
					Times(0).
					Return(models.Gateway{}, nil)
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
			var request *http.Request
			url := "/payment/gateway"
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPost, url, errReader(0))
			} else {
				request, err = http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-role", "ADMIN")
			assert.NoError(t, err)

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}

func TestGetByIDGatewayAPI(t *testing.T) {
	gateway := models.Gateway{
		Name:        "aapa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	gateway.ID = 1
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
				store.EXPECT().
					FindByIdGateway(gomock.Eq(gateway.ID)).
					Times(1).
					Return(gateway, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
				//requireBodyMatchPromocode(t, recorder.Body, promocode)
			},
		},
		{
			name: "NotFound",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdGateway(gomock.Any()).
					Times(0).
					Return(models.Gateway{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "InternalError",
			PID:  strconv.FormatUint(uint64(gateway.ID), 10),
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdGateway(gomock.Eq(gateway.ID)).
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

			url := fmt.Sprintf("/payment/gateway/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestUpdateGatewayAPI(t *testing.T) {
	gateway := models.Gateway{
		Name:        "aapa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	gateway.ID = 1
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
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "1",
			body: gin.H{
				"name":        "aapa",
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdGateway(gomock.Eq(uint(gateway.ID))).Times(1).Return(gateway, nil)
				store.EXPECT().UpdateGateway(gateway).Times(1).Return(gateway, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusCreated, recorder.Code)
			},
		},
		{
			name:   "IO-UTIL-ERROR",
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdGateway(gomock.Eq(uint(gateway.ID))).Times(1).Return(gateway, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "UnprocessedEnitity",
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "1",
			body: gin.H{
				"name":        55555,
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdGateway(gomock.Eq(uint(gateway.ID))).Times(1).Return(gateway, nil)
				store.EXPECT().UpdateGateway(gomock.Any()).Times(0).Return(models.Gateway{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name:   "FindInternalError",
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "1",
			body: gin.H{
				"name":        "aapa",
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdGateway(gomock.Any()).Times(1).Return(models.Gateway{}, sql.ErrConnDone)
				store.EXPECT().UpdateGateway(gomock.Any()).Times(0).Return(gateway, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "InternalServerError",
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "1",
			body: gin.H{
				"name":        "aapa",
				"description": "taaqTqK38Y",
				"init_url":    "https://secure.payu.in.dd",
				"success_url": "https://api.test.01cloud.dev/payment/payu/successs",
				"failure_url": "https://api.test.01cloud.dev/payment/payu/failures",
				"active":      true,
			},

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdGateway(gomock.Eq(uint(gateway.ID))).Times(1).Return(gateway, nil)
				store.EXPECT().UpdateGateway(gomock.Any()).Times(1).Return(models.Gateway{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "NotFoundHeader",
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdGateway(gomock.Any()).
					Times(0).
					Return(models.Gateway{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "NotFoundID",
			PID:    "rrr",
			Header: "1",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdGateway(gomock.Any()).
					Times(0).
					Return(models.Gateway{}, nil)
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
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()
			// Marshal body data to JSON
			data, err := json.Marshal(tc.body)
			assert.NoError(t, err)
			var request *http.Request
			url := fmt.Sprintf("/payment/gateway/%v", tc.PID)
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPut, url, errReader(0))
			} else {
				request, err = http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-role", "ADMIN")
			request.Header.Add("x-user-id", tc.Header)
			require.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}

}

func TestDeleteGatewayAPI(t *testing.T) {
	gateway := models.Gateway{
		Name:        "aapa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	gateway.ID = 1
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
				store.EXPECT().DeleteGateway(uint(gateway.ID)).Times(1).Return(int64(1), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "InternalError",
			Header: "1",
			PID:    "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteGateway(gomock.Any()).
					Times(1).
					Return(int64(0), sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "NotFoundHeader",
			PID:    strconv.FormatUint(uint64(gateway.ID), 10),
			Header: "",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteGateway(gomock.Any()).
					Times(0).
					Return(int64(0), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:   "NotFoundID",
			PID:    "rrr",
			Header: "1",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteGateway(gomock.Any()).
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

			url := fmt.Sprintf("/payment/gateway/%v", tc.PID)
			request, err := http.NewRequest(http.MethodDelete, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", tc.Header)
			request.Header.Add("x-user-role", "ADMIN")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}
