package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestTransactionCreate(t *testing.T) {
	transaction := Transaction{
		Title:       "Invoice for June",
		UserID:      1,
		Amount:      20.00,
		GatewayID:   2,
		RefrenceID:  "ABC123",
		PaymentMode: "cc",
		PayLoad:     "data&data&data",
		Status:      "success",
	}
	transaction.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT`)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	server.Mock.ExpectCommit()
	server.Mock.ExpectBegin()
	server.Mock.MatchExpectationsInOrder(false)
	saved, err := server.store.CreateTransaction(transaction)
	if err != nil {
		t.Errorf("this is the error getting the PromoCode: %v\n", err)
		return
	}
	_, err = server.store.CreateTransaction(Transaction{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, saved.Amount, transaction.Amount)
	assert.Equal(t, saved.PaymentMode, transaction.PaymentMode)
	assert.Equal(t, saved.Status, transaction.Status)
}

func TestFindByIDTransaction(t *testing.T) {
	transaction := Transaction{
		Title:       "Invoice for June",
		UserID:      1,
		Amount:      20.00,
		GatewayID:   2,
		RefrenceID:  "ABC123",
		PaymentMode: "cc",
		PayLoad:     "data&data&data",
		Status:      "success",
	}
	transaction.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id", "invoice_id",
		"gateway_id", "reference_id", "payment_mode", "payload", "status"}).AddRow(1, time.Now(), time.Now(), transaction.Title, transaction.UserID, transaction.Amount, transaction.GatewayID,
		transaction.RefrenceID, transaction.PaymentMode, transaction.PayLoad, transaction.Status))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	testtransaction, err := server.store.FindByIdTransaction(transaction.ID)
	if err != nil {
		t.Errorf("this is the error getting one PromoCode: %v\n", err)
		return
	}
	assert.NotNil(t, testtransaction)
	assert.NoError(t, err)
}

// func TestFindByInvoiceIdTransaction(t *testing.T) {
// 	transaction := Transaction{
// 		Title:  "Invoice for June",
// 		UserID: 1,
// 		Amount: 20.00,
// 		//InvoiceID:   123,
// 		GatewayID:   2,
// 		RefrenceID:  "ABC123",
// 		PaymentMode: "cc",
// 		PayLoad:     "data&data&data",
// 		Status:      "success",
// 	}
// 	transaction.ID = 1
// 	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id", "amount", "invoice_id",
// 		"gateway_id", "reference_id", "payment_mode", "payload", "status"}).AddRow(1, time.Now(), time.Now(), transaction.Title, transaction.UserID, transaction.Amount, transaction.InvoiceID, transaction.GatewayID,
// 		transaction.RefrenceID, transaction.PaymentMode, transaction.PayLoad, transaction.Status))
// 	server.Mock.ExpectCommit()
// 	server.Mock.MatchExpectationsInOrder(false)
// 	testtransaction, err := server.store.FindByInvoiceIdTransaction(transaction.InvoiceID)
// 	if err != nil {
// 		t.Errorf("this is the error getting one transaction: %v\n", err)
// 		return
// 	}
// 	assert.NotNil(t, testtransaction)
// 	assert.NoError(t, err)
// }

func TestFilterTransactionByStatus(t *testing.T) {
	user := User{
		FirstName: "test",
		LastName:  "test",
		Email:     "test@test.com",
	}
	user.ID = 1
	transaction := Transaction{
		Title:       "Invoice for June",
		UserID:      1,
		User:        &user,
		Amount:      20.00,
		GatewayID:   2,
		RefrenceID:  "ABC123",
		PaymentMode: "cc",
		PayLoad:     "data&data&data",
		Status:      "success",
	}
	transaction.ID = 1
	type Query struct {
		userID        uint64
		page          uint64
		size          uint64
		status        string
		query         string
		startdate     string
		enddate       string
		sortColunm    string
		sortDirection string
	}
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id", "amount",
		"gateway_id", "reference_id", "payment_mode", "payload", "status"}).AddRow(1, time.Now(), time.Now(), transaction.Title, transaction.UserID, transaction.Amount, transaction.GatewayID,
		transaction.RefrenceID, transaction.PaymentMode, transaction.PayLoad, transaction.Status))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "first_name", "last_name",
		"email"}).AddRow(1, time.Now(), time.Now(), user.FirstName,
		user.LastName, user.Email))
	q := Query{
		userID:    1,
		status:    "true",
		query:     "hello",
		startdate: time.Now().String(),
		enddate:   time.Now().AddDate(1, 1, 1).String(),
	}
	pc, c, err := server.store.FilterTransactionByStatus(q.userID, q.page, q.size, q.status, q.startdate, q.enddate, q.query, q.sortColunm, q.sortDirection)
	if err != nil {
		t.Errorf("this is the error getting the transactions: %v\n", err)
		return
	}
	qe := Query{}
	_, _, err = server.store.FilterTransactionByStatus(qe.userID, qe.page, qe.size, qe.status, qe.startdate, qe.enddate, qe.query, qe.sortColunm, qe.sortDirection)
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, len(pc), 1)
	assert.Equal(t, c, int64(0))
}

func TestTransaction_Delete(t *testing.T) {
	transaction := Transaction{
		Title:       "Invoice for June",
		UserID:      1,
		Amount:      20.00,
		GatewayID:   2,
		RefrenceID:  "ABC123",
		PaymentMode: "cc",
		PayLoad:     "data&data&data",
		Status:      "success",
	}
	transaction.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id", "amount",
			"gateway_id", "reference_id", "payment_mode", "payload", "status"}).AddRow(1, time.Now(), time.Now(), transaction.Title, transaction.UserID, transaction.Amount, transaction.GatewayID,
			transaction.RefrenceID, transaction.PaymentMode, transaction.PayLoad, transaction.Status))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	isDeleted, err := server.store.DeleteTransaction(transaction.ID)
	if err != nil {
		t.Errorf("this is the error deleting the user: %v\n", err)
		return
	}

	assert.Equal(t, isDeleted, int64(1))
}

func TestTransaction_Update(t *testing.T) {
	transaction := Transaction{
		Title:       "Invoice for June",
		UserID:      1,
		Amount:      20.00,
		GatewayID:   2,
		RefrenceID:  "ABC123",
		PaymentMode: "cc",
		PayLoad:     "data&data&data",
		Status:      "success",
	}
	transaction.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id", "amount",
			"gateway_id", "reference_id", "payment_mode", "payload", "status"}).AddRow(1, time.Now(), time.Now(), transaction.Title, transaction.UserID, transaction.Amount, transaction.GatewayID,
			transaction.RefrenceID, transaction.PaymentMode, transaction.PayLoad, transaction.Status))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id", "amount", "invoice_id",
			"gateway_id", "reference_id", "payment_mode", "payload", "status"}).AddRow(1, time.Now(), time.Now(), " Title", 3, 22, 4, 5,
			3, "mmm", "jkjk", "fail"))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	upc, err := server.store.UpdateTransaction(transaction)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	assert.Equal(t, upc.Title, transaction.Title)
	assert.Equal(t, upc.PaymentMode, transaction.PaymentMode)
}
