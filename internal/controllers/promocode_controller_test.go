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

func TestCreatePromocodeSettingAPI(t *testing.T) {
	testCases := []struct {
		name          string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(recoder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			body: gin.H{
				"title":      "test",
				"code":       "ABCDEF",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				promocode := models.PromoCode{
					Title:     "test",
					Code:      "ABCDEF",
					IsPercent: true,
					Discount:  11,
					Limit:     3,
					Count:     1,
					Active:    true,
				}
				store.EXPECT().IsPromocodeExists(promocode.Code, gomock.Any()).Times(1).Return(false)
				store.EXPECT().
					CreatePromocode(gomock.Any()).
					Times(1).
					Return(promocode, nil)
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
			name: "VALIDATE-ERROR",
			body: gin.H{
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "DUPLICATE_CODE_CHECK",
			body: gin.H{
				"title":      "test",
				"code":       "ABCDEF",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				promocode := models.PromoCode{
					Title:     "test",
					Code:      "ABCDEF",
					IsPercent: true,
					Discount:  11,
					Limit:     3,
					Count:     1,
					Active:    true,
				}
				store.EXPECT().IsPromocodeExists(promocode.Code, gomock.Any()).Times(1).Return(true)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusConflict, recorder.Code)
			},
		},
		{
			name: "InternalError",
			body: gin.H{
				"title":      "hello",
				"code":       "ABCDEF",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().IsPromocodeExists(gomock.Any(), gomock.Any()).Times(1).Return(false)
				store.EXPECT().
					CreatePromocode(gomock.Any()).
					Times(1).
					Return(models.PromoCode{}, sql.ErrConnDone)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "UnprocessableEnitity",
			body: gin.H{
				"title":      67,
				"code":       "111",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					CreatePromocode(gomock.Any()).
					Times(0).
					Return(models.PromoCode{}, nil)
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
			url := "/payment/promocode"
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

func TestUpdatePromocodeAPI(t *testing.T) {
	promocode := models.PromoCode{
		Title:     "test",
		Code:      "11111",
		IsPercent: true,
		Discount:  11,
		Limit:     3,
		Count:     1,
		Active:    true,
	}
	testCases := []struct {
		name          string
		PID           string
		body          gin.H
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  strconv.FormatUint(uint64(promocode.ID), 10),
			body: gin.H{
				"title":      "test",
				"code":       "11111",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdPromocode(gomock.Eq(uint(promocode.ID))).Times(1).Return(promocode, nil)
				store.EXPECT().IsPromocodeExists(promocode.Code, gomock.Any()).Times(1).Return(false)
				store.EXPECT().UpdatePromocode(promocode).Times(1).Return(promocode, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusCreated, recorder.Code)
			},
		},
		{
			name: "IO-UTIL-ERROR",
			PID:  strconv.FormatUint(uint64(promocode.ID), 10),
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdPromocode(gomock.Eq(uint(promocode.ID))).Times(1).Return(promocode, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "UnprocessedEnitity",
			PID:  strconv.FormatUint(uint64(promocode.ID), 10),
			body: gin.H{
				"title":      "hello",
				"code":       234,
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdPromocode(gomock.Eq(uint(promocode.ID))).Times(1).Return(promocode, nil)
				store.EXPECT().UpdatePromocode(gomock.Any()).Times(0).Return(models.PromoCode{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "FindInternalError",
			PID:  strconv.FormatUint(uint64(promocode.ID), 10),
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
				store.EXPECT().FindByIdPromocode(gomock.Any()).Times(1).Return(models.PromoCode{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "DUPLICATE_CODE_CHECK",
			PID:  strconv.FormatUint(uint64(promocode.ID), 10),
			body: gin.H{
				"title":      "test",
				"code":       "11111",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdPromocode(gomock.Eq(uint(promocode.ID))).Times(1).Return(promocode, nil)
				store.EXPECT().IsPromocodeExists(promocode.Code, gomock.Eq(uint(promocode.ID))).Times(1).Return(true)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusConflict, recorder.Code)
			},
		},
		{
			name: "InternalServerError",
			PID:  strconv.FormatUint(uint64(promocode.ID), 10),
			body: gin.H{
				"title":      "test",
				"code":       "11111",
				"is_percent": true,
				"discount":   11,
				"limit":      3,
				"count":      1,
				"active":     true,
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdPromocode(gomock.Eq(uint(promocode.ID))).Times(1).Return(promocode, nil)
				store.EXPECT().IsPromocodeExists(promocode.Code, gomock.Any()).Times(1).Return(false)
				store.EXPECT().UpdatePromocode(gomock.Any()).Times(1).Return(models.PromoCode{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name: "NotFound",
			PID:  "rrr",

			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdPromocode(gomock.Any()).
					Times(0).
					Return(models.PromoCode{}, nil)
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
			server := newTestServer(t, store)
			recorder := httptest.NewRecorder()
			// Marshal body data to JSON
			data, err := json.Marshal(tc.body)
			assert.NoError(t, err)
			var request *http.Request
			url := fmt.Sprintf("/payment/promocode/%v", tc.PID)
			if tc.name == "IO-UTIL-ERROR" {
				request, err = http.NewRequest(http.MethodPut, url, errReader(0))
			} else {
				request, err = http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
			}
			request.Header.Add("x-user-role", "ADMIN")
			require.NoError(t, err)
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}

}

func TestGetByIDPromocodeAPI(t *testing.T) {
	promocode := models.PromoCode{
		Title:      "test",
		Code:       "111",
		IsPercent:  true,
		ExpiryDate: "01-02-1990",
		Discount:   11,
		Limit:      3,
		Count:      1,
		Active:     true,
	}
	promocode.ID = 1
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
					FindByIdPromocode(gomock.Eq(promocode.ID)).
					Times(1).
					Return(promocode, nil)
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
					FindByIdPromocode(gomock.Any()).
					Times(0).
					Return(models.PromoCode{}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnprocessableEntity, recorder.Code)
			},
		},
		{
			name: "InternalError",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByIdPromocode(gomock.Eq(promocode.ID)).
					Times(1).
					Return(models.PromoCode{}, sql.ErrConnDone)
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

			url := fmt.Sprintf("/payment/promocode/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-role", "ADMIN")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestGetByCodePromocodeAPI(t *testing.T) {
	promocode := models.PromoCode{
		Title:      "test",
		Code:       "111",
		IsPercent:  true,
		ExpiryDate: "01-02-1990",
		Discount:   11,
		Limit:      3,
		Count:      1,
		Active:     true,
	}
	promocode.ID = 1
	testCases := []struct {
		name          string
		PID           string
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			PID:  "111",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByPromoCode(gomock.Eq(promocode.Code)).
					Times(1).
					Return(promocode, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
				//requireBodyMatchPromocode(t, recorder.Body, promocode)
			},
		},
		{
			name: "InternalError",
			PID:  "111",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindByPromoCode(gomock.Eq(promocode.Code)).
					Times(1).
					Return(models.PromoCode{}, sql.ErrConnDone)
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

			url := fmt.Sprintf("/payment/promocode/code/%v", tc.PID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-role", "ADMIN")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestDeletePromocodeAPI(t *testing.T) {
	promocode := models.PromoCode{
		Title:      "test",
		Code:       "111",
		IsPercent:  true,
		ExpiryDate: "01-02-1990",
		Discount:   11,
		Limit:      3,
		Count:      0,
		Active:     true,
	}
	promocode.ID = 1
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
				store.EXPECT().FindByIdPromocode(uint(promocode.ID)).Times(1).Return(promocode, nil)
				store.EXPECT().DeletePromocode(uint(promocode.ID)).Times(1).Return(int64(1), nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalError",
			PID:  "1",
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().FindByIdPromocode(uint(promocode.ID)).Times(1).Return(promocode, nil)
				store.EXPECT().
					DeletePromocode(gomock.Any()).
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
					DeletePromocode(gomock.Any()).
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

			url := fmt.Sprintf("/payment/promocode/%v", tc.PID)
			request, err := http.NewRequest(http.MethodDelete, url, nil)
			assert.NoError(t, err)
			request.Header.Add("x-user-role", "ADMIN")
			server.Router.ServeHTTP(recorder, request)
			//check response
			tc.checkResponse(t, recorder)
		})
	}
}

func TestFindPromocodeFilterByStatusAPI(t *testing.T) {
	promocode := []models.PromoCode{
		{
			Title:     "test",
			Code:      "111",
			IsPercent: true,
			Discount:  11,
			Limit:     3,
			Count:     1,
			Active:    true,
		},
		{
			Title:     "test",
			Code:      "111",
			IsPercent: true,
			Discount:  11,
			Limit:     3,
			Count:     1,
			Active:    true,
		},
	}
	promoCodeTotal := models.PromoCodeTotal{
		Count:         10,
		TotalDiscount: 100,
	}
	promocode[0].ID = 1
	promocode[1].ID = 2
	type Query struct {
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
				status:        "true",
				query:         "test",
				page:          1,
				size:          5,
				sortColunm:    "id",
				sortDirection: "desc",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindPromocodeFilterByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return(promocode, promoCodeTotal, nil)
			},
			checkResponse: func(recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name: "InternalError",
			query: Query{
				status: "true",
				query:  "test",
			},
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					FindPromocodeFilterByStatus(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Times(1).
					Return([]models.PromoCode{}, promoCodeTotal, sql.ErrConnDone)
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

			url := "/payment/promocode"
			request, err := http.NewRequest(http.MethodGet, url, nil)
			request.Header.Add("x-user-role", "ADMIN")
			require.NoError(t, err)

			// Add query parameters to request URL
			q := request.URL.Query()
			q.Add("page", fmt.Sprintf("%d", tc.query.page))
			q.Add("page", fmt.Sprintf("%d", tc.query.size))
			q.Add("status", fmt.Sprintf(tc.query.status))
			q.Add("search", fmt.Sprintf(tc.query.query))
			request.URL.RawQuery = q.Encode()

			server.Router.ServeHTTP(recorder, request)
			tc.checkResponse(recorder)
		})
	}
}
