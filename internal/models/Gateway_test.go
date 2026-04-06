package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestGatewayCreate(t *testing.T) {
	gateway := Gateway{
		Name:        "aa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT`)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	server.Mock.ExpectCommit()
	server.Mock.ExpectBegin()
	server.Mock.MatchExpectationsInOrder(false)
	saved, err := server.store.CreateGateway(gateway)
	if err != nil {
		t.Errorf("this is the error getting the gateway: %v\n", err)
		return
	}
	_, err = server.store.CreateGateway(Gateway{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, saved.Name, gateway.Name)
	assert.Equal(t, saved.Description, gateway.Description)
	assert.Equal(t, saved.InitUrl, gateway.InitUrl)
	assert.Equal(t, saved.SuccessUrl, gateway.SuccessUrl)
}

func TestFindGateway(t *testing.T) {
	var testgateway []Gateway
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "active"}).AddRow(1, time.Now(), time.Now(), "aa", "taaqTqK38Y", "https://secure.payu.in.dd",
		"https://api.test.01cloud.dev/payment/payu/successs", "https://api.test.01cloud.dev/payment/payu/failures", true))
	testgateway, err = server.store.FindAllGateway()

	if err != nil {
		t.Errorf("this is the error getting the invoice items: %v\n", err)
		return
	}
	_, err = server.store.FindAllGateway()
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, len(testgateway), 1)
}
func TestFindActiveGateway(t *testing.T) {
	var testgateway []Gateway
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "active"}).AddRow(1, time.Now(), time.Now(), "aa", "taaqTqK38Y", "https://secure.payu.in.dd",
		"https://api.test.01cloud.dev/payment/payu/successs", "https://api.test.01cloud.dev/payment/payu/failures", true))
	testgateway, err = server.store.FindActiveGateway()

	if err != nil {
		t.Errorf("this is the error getting the invoice items: %v\n", err)
		return
	}
	assert.Equal(t, len(testgateway), 1)
}
func TestGateway_Find(t *testing.T) {
	gateway := Gateway{
		Name:        "aa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Active:      true,
	}
	gateway.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "active"}).AddRow(1, time.Now(), time.Now(), "aa", "taaqTqK38Y", "https://secure.payu.in.dd",
		"https://api.test.01cloud.dev/payment/payu/successs", "https://api.test.01cloud.dev/payment/payu/failures", true))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByIdGateway(gateway.ID)
	if err != nil {
		t.Errorf("this is the error getting one gateway: %v\n", err)
		return
	}
	assert.NotNil(t, fpc)
	assert.NoError(t, err)
}

func TestGateway_FindCode(t *testing.T) {
	gateway := Gateway{
		Name:        "aa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Code:        "payu",
		Active:      true,
	}
	gateway.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "code", "active"}).AddRow(1, time.Now(), time.Now(), "aa", "taaqTqK38Y", "https://secure.payu.in.dd",
		"https://api.test.01cloud.dev/payment/payu/successs", "https://api.test.01cloud.dev/payment/payu/failures", "payu", true))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByCodeGateway(gateway.Code)
	if err != nil {
		t.Errorf("this is the error getting one gateway: %v\n", err)
		return
	}
	assert.NotNil(t, fpc)
	assert.NoError(t, err)
}

func TestGateway_Delete(t *testing.T) {
	gateway := Gateway{
		Name:        "aa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Code:        "payu",
		Active:      true,
	}
	gateway.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "code", "active"}).AddRow(1, time.Now(), time.Now(), "aa", "taaqTqK38Y", "https://secure.payu.in.dd",
			"https://api.test.01cloud.dev/payment/payu/successs", "https://api.test.01cloud.dev/payment/payu/failures", "payu", true))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	isDeleted, err := server.store.DeleteGateway(gateway.ID)
	if err != nil {
		t.Errorf("this is the error deleting the user: %v\n", err)
		return
	}
	assert.Equal(t, isDeleted, int64(1))
}

func TestGateway_Update(t *testing.T) {
	gateway := Gateway{
		Name:        "aa",
		Description: "taaqTqK38Y",
		InitUrl:     "https://secure.payu.in.dd",
		SuccessUrl:  "https://api.test.01cloud.dev/payment/payu/successs",
		FailureUrl:  "https://api.test.01cloud.dev/payment/payu/failures",
		Code:        "payu",
		Active:      true,
	}
	gateway.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "code", "active"}).AddRow(1, time.Now(), time.Now(), "aa", "taaqTqK38Y", "https://secure.payu.in.dd",
			"https://api.test.01cloud.dev/payment/payu/successs", "https://api.test.01cloud.dev/payment/payu/failures", "payu", true))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "description", "init_url", "success_url", "failure_url", "code", "active"}).AddRow(1, time.Now(), time.Now(), "a", "qTqK38Y", "https://secure.payu.in",
			"https://api.test.01cloud.dev/payment/payu/succes", "https://api.test.01cloud.dev/payment/payu/failur", "payu", true))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	upc, err := server.store.UpdateGateway(gateway)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	_, err = server.store.UpdateGateway(Gateway{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, upc.Name, gateway.Name)
	assert.Equal(t, upc.Description, gateway.Description)
	assert.Equal(t, upc.InitUrl, gateway.InitUrl)
}
