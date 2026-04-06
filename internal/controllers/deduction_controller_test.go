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
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateDeductionAPI(t *testing.T) {
	testCases := []struct {
		name          string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(recoder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			body: gin.H{
				"name":       "tax",
				"value":      11,
				"is_percent": true,
				"country":    "Nepal",
			},
			buildStubs: func(store *mockdb.MockStore) {
				deduction := models.Deduction{
					Name:      "aa",
					Value:     11,
					IsPercent: true,
					Country:   "Nepal",
				}
				store.EXPECT().
					CreateDeduction(gomock.Any()).
					Times(1).
					Return(deduction, nil)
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
				"value":       11,
				"is_percent":  true,
				"country":     "Nepal",
				"description": "VAT",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					CreateDeduction(gomock.Any()).
					Times(1).
					Return(models.Deduction{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "UnprocessableEnitity",
			body: gin.H{
				"name":       34,
				"value":      11,
				"is_percent": true,
				"country":    "Ne",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					CreateDeduction(gomock.Any()).
					Times(0).
					Return(models.Deduction{}, nil)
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
			url := "/payment/deduction"
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPost, url, errReader(0))
			} else {
				request, err = http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-id", "1")
			assert.NoError(t, err)

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}

func TestUpdateDeductionAPI(t *testing.T) {
	deduction := models.Deduction{
		Name:          "tax",
		Value:         11,
		IsPercent:     true,
		Country:       "Nepal",
		Attributes:    "attributes",
		Description:   "VAT",
		EffectiveDate: time.Now(),
	}
	deduction.ID = 1
	deduction.UpdatedAt = time.Now()
	testCases := []struct {
		name          string
		PID           string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  fmt.Sprint(deduction.ID),
			body: gin.H{
				"name":        "tax",
				"value":       11,
				"is_percent":  true,
				"country":     "Nepal",
				"attributes":  "attibutes",
				"description": "VAT",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdDeduction(gomock.Eq(uint(deduction.ID))).Times(1).Return(deduction, nil)
				store.EXPECT().UpdateDeduction(deduction).Times(1).Return(deduction, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusCreated, recorder.Code)
			},
		},

		{
			name: "IO-UTIL-ERROR",
			PID:  strconv.FormatUint(uint64(deduction.ID), 10),
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdDeduction(gomock.Eq(uint(deduction.ID))).Times(1).Return(deduction, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "FindInternalError",
			PID:  strconv.FormatUint(uint64(deduction.ID), 10),
			body: gin.H{
				"name":       "tax",
				"value":      11,
				"is_percent": true,
				"country":    "Nepal",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdDeduction(gomock.Any()).Times(1).Return(models.Deduction{}, sql.ErrConnDone)
				store.EXPECT().UpdateDeduction(gomock.Any()).Times(0).Return(deduction, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "InternalServerError",
			PID:  strconv.FormatUint(uint64(deduction.ID), 10),
			body: gin.H{
				"name":       "VAT",
				"value":      11,
				"is_percent": true,
				"country":    "Nepal",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdDeduction(gomock.Eq(uint(deduction.ID))).Times(1).Return(deduction, nil)
				store.EXPECT().UpdateDeduction(gomock.Any()).Times(1).Return(models.Deduction{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "NotFoundID",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdDeduction(gomock.Any()).
					Times(0).
					Return(models.Deduction{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, recorder.Code)
			},
		},
		{
			name: "UnprocessableEnitity",
			PID:  fmt.Sprint(deduction.ID),
			body: gin.H{
				"name":       34,
				"value":      11,
				"is_percent": true,
				"country":    "Ne",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdDeduction(gomock.Eq(uint(deduction.ID))).Times(1).Return(deduction, nil)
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
			var request *http.Request
			assert.NoError(t, err)
			url := fmt.Sprintf("/payment/deduction/%v", tc.PID)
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

func TestGetByIDDeductionAPI(t *testing.T) {
	deduction := models.Deduction{
		Name:          "tax",
		Value:         11,
		IsPercent:     true,
		Country:       "Nepal",
		Description:   "VAT",
		Attributes:    "attributes",
		EffectiveDate: time.Now(),
	}
	deduction.ID = 1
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
					FindByIdDeduction(gomock.Eq(deduction.ID)).
					Times(1).
					Return(deduction, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
				//requireBodyMatchPromocode(t, recorder.Body, promocode)
			},
		},
		{
			name: "NotFoundID",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdDeduction(gomock.Any()).
					Times(0).
					Return(models.Deduction{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "InternalError",
			PID:  strconv.FormatUint(uint64(deduction.ID), 10),
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdDeduction(gomock.Eq(deduction.ID)).
					Times(1).
					Return(models.Deduction{}, sql.ErrConnDone)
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

			url := fmt.Sprintf("/payment/deduction/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestDeleteDeductionAPI(t *testing.T) {
	deduction := models.Deduction{
		Name:          "tax",
		Value:         11,
		IsPercent:     true,
		Country:       "Nepal",
		Description:   "VAT",
		Attributes:    "attributes",
		EffectiveDate: time.Now(),
	}
	deduction.ID = 1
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
				store.EXPECT().DeleteDeduction(uint(deduction.ID)).Times(1).Return(int64(1), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNoContent, recorder.Code)
			},
		},
		{
			name: "InternalError",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteDeduction(gomock.Any()).
					Times(1).
					Return(int64(0), sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "NotFoundID",
			PID:  "rrr",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteDeduction(gomock.Any()).
					Times(0).
					Return(int64(0), nil)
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

			url := fmt.Sprintf("/payment/deduction/%v", tc.PID)
			request, err := http.NewRequest(http.MethodDelete, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-id", "1")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestFindAllDeductionAPI(t *testing.T) {
	deduction := []models.Deduction{
		{
			Name:          "tax",
			Value:         11,
			IsPercent:     true,
			Country:       "Nepal",
			Description:   "VAT",
			Attributes:    "attributes",
			EffectiveDate: time.Now(),
		},
		{
			Name:          "tax",
			Value:         11,
			IsPercent:     true,
			Country:       "Nepal",
			Description:   "VAT",
			Attributes:    "attributes",
			EffectiveDate: time.Now(),
		},
	}
	deduction[0].ID = 1
	deduction[1].ID = 2
	type Query struct {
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
				query:         "test",
				page:          1,
				size:          5,
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				var count int64 = 2
				store.EXPECT().
					FilterDeduction(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(deduction, count, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "Limit",
			query: Query{
				query:         "test",
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				var count int64 = 2
				store.EXPECT().
					FilterDeduction(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(deduction, count, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalError",
			query: Query{
				query:         "test",
				page:          1,
				size:          5,
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				var count int64 = 0
				store.EXPECT().
					FilterDeduction(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return([]models.Deduction{}, count, sql.ErrConnDone)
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

			url := "/payment/deduction"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
			require.NoError(t, err)

			// Add query parameters to request URL
			q := request.URL.Query()
			q.Add("page", fmt.Sprintf("%d", tc.query.page))
			q.Add("size", fmt.Sprintf("%d", tc.query.size))
			q.Add("search", fmt.Sprintf(tc.query.query))
			request.URL.RawQuery = q.Encode()

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}
