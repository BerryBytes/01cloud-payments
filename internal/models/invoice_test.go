package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestInvoiceCreate(t *testing.T) {
	invoice := Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT`)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	server.Mock.ExpectCommit()
	server.Mock.ExpectBegin()
	server.Mock.MatchExpectationsInOrder(false)
	saved, err := server.store.CreateInvoice(invoice)
	if err != nil {
		t.Errorf("this is the error getting the PromoCode: %v\n", err)
		return
	}
	_, err = server.store.CreateInvoice(Invoice{})
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, saved.TotalCost, invoice.TotalCost)
	assert.Equal(t, saved.UserID, invoice.UserID)
	assert.Equal(t, saved.DeductionID, invoice.DeductionID)
}

func TestInvoice_Find(t *testing.T) {
	invoiceitems := []InvoiceItems{
		{
			InvoiceID:  1,
			UserID:     1,
			Particular: "testa",
			Rate:       5,
			Days:       10,
			Total:      50,
		},
		{
			InvoiceID:  1,
			UserID:     1,
			Particular: "testb",
			Rate:       5,
			Days:       10,
			Total:      50,
		},
	}
	deduction := Deduction{
		Name:      "VAT",
		Value:     13,
		IsPercent: true,
		Country:   "Nepal",
	}
	deduction.ID = 1
	invoice := Invoice{
		UserID:       1,
		TotalCost:    400,
		DeductionID:  1,
		Deduction:    &deduction,
		InvoiceItems: invoiceitems,
		IsPaid:       false,
	}
	invoice.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "total_cost", "user_id", "deduction_id"}).AddRow(1, time.Now(), time.Now(), invoice.TotalCost, invoice.UserID, invoice.DeductionID))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "invoice_id", "user_id",
		"particular", "rate", "days", "total"}).AddRow(1, time.Now(), time.Now(), invoice.ID, invoiceitems[0].UserID, invoiceitems[0].Particular,
		invoiceitems[0].Rate, invoiceitems[0].Days, invoiceitems[0].Total))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "name", "value", "is_percent", "country"}).AddRow(1, time.Now(), time.Now(), deduction.Name, deduction.Value, deduction.IsPercent, deduction.Country))

	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByIdInvoice(invoice.ID)
	assert.NotNil(t, fpc)
	assert.NoError(t, err)
	_, err = server.store.FindByIdInvoice(invoice.ID)
	if err != nil {
		assert.Error(t, err)
		return
	}
}

func TestInvoice_FindInvoiceByUser(t *testing.T) {
	invoice := Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "total_cost", "user_id", "deduction_id"}).AddRow(1, time.Now(), time.Now(), invoice.TotalCost, invoice.UserID, invoice.DeductionID))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByUserIdInvoice(invoice.UserID)
	if err != nil {
		t.Errorf("this is the error getting one PromoCode: %v\n", err)
		return
	}
	assert.NotNil(t, fpc)
	assert.NoError(t, err)

}

func TestInvoice_FindByLastPaid(t *testing.T) {
	invoice := Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "total_cost", "user_id", "deduction_id"}).AddRow(1, time.Now(), time.Now(), invoice.TotalCost, invoice.UserID, invoice.DeductionID))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	fpc, err := server.store.FindByUserIdLastPaidInvoice(invoice.UserID)
	if err != nil {
		t.Errorf("this is the error getting one PromoCode: %v\n", err)
		return
	}
	assert.NotNil(t, fpc)
	assert.NoError(t, err)
}

func TestInvoice_Delete(t *testing.T) {
	invoice := Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "total_cost", "user_id", "deduction_id"}).AddRow(1, time.Now(), time.Now(), invoice.TotalCost, invoice.UserID, invoice.DeductionID))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	isDeleted, err := server.store.DeleteInvoice(invoice.ID)
	if err != nil {
		t.Errorf("this is the error deleting the user: %v\n", err)
		return
	}
	assert.Equal(t, isDeleted, int64(1))
}

func TestInvoice_Update(t *testing.T) {
	invoice := Invoice{
		UserID:      1,
		TotalCost:   400,
		DeductionID: 1,
	}
	invoice.ID = 1
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "total_cost", "user_id", "deduction_id"}).AddRow(1, time.Now(), time.Now(), invoice.TotalCost, invoice.UserID, invoice.DeductionID))
	server.Mock.ExpectExec(regexp.QuoteMeta(`UPDATE`)).WillReturnResult(
		sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at", "total_cost", "user_id", "deduction_id"}).AddRow(1, time.Now(), time.Now(), 3000, 2, 2))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	upc, err := server.store.UpdateInvoice(invoice)
	if err != nil {
		t.Errorf("this is the error updating the invoice: %v\n", err)
		return
	}
	assert.Equal(t, upc.UserID, invoice.UserID)
	assert.Equal(t, upc.TotalCost, invoice.TotalCost)
	assert.Equal(t, upc.DeductionID, invoice.DeductionID)
}

func TestFilterInvoiceByStatus(t *testing.T) {
	user := User{
		FirstName: "test",
		LastName:  "test",
		Email:     "test@test.com",
	}
	user.ID = 1
	invoiceitems := []InvoiceItems{
		{
			InvoiceID:  1,
			UserID:     1,
			Particular: "testa",
			Rate:       5,
			Days:       10,
			Total:      50,
		},
		{
			InvoiceID:  1,
			UserID:     1,
			Particular: "testb",
			Rate:       5,
			Days:       10,
			Total:      50,
		},
	}
	deduction := Deduction{
		Name:      "VAT",
		Value:     13,
		IsPercent: true,
		Country:   "Nepal",
	}

	invoice := Invoice{
		Title:        "Invoice for June",
		Remarks:      "test",
		User:         &user,
		UserID:       1,
		StartDate:    time.Now(),
		EndDate:      time.Now().AddDate(1, 1, 1),
		SubTotal:     100,
		DeductAmount: 13,
		TotalCost:    113,
		DeductionID:  1,
		IsPaid:       true,
		Deduction:    &deduction,
		InvoiceItems: invoiceitems,
	}
	invoice.ID = 1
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
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "title", "user_id",
		"deduct_amount", "total_cost", "is_paid"}).AddRow(1, time.Now(), time.Now(), invoice.Title, invoice.UserID, invoice.DeductAmount,
		invoice.TotalCost, invoice.IsPaid))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "invoice_id", "user_id",
		"particular", "rate", "days", "total"}).AddRow(1, time.Now(), time.Now(), invoice.ID, invoiceitems[0].UserID, invoiceitems[0].Particular,
		invoiceitems[0].Rate, invoiceitems[0].Days, invoiceitems[0].Total))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "first_name", "last_name",
		"email"}).AddRow(1, time.Now(), time.Now(), user.FirstName,
		user.LastName, user.Email))
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "first_name", "last_name",
		"email"}).AddRow(1, time.Now(), time.Now(), user.FirstName,
		user.LastName, user.Email))
	q := Query{
		userID:    1,
		status:    "true",
		query:     "hello",
		startdate: invoice.StartDate.String(),
		enddate:   invoice.EndDate.String(),
	}
	pc, c, err := server.store.FilterInvoiceByStatus(q.userID, q.page, q.size, q.status, q.startdate, q.enddate, q.query, q.sortColunm, q.sortDirection)
	if err != nil {
		t.Errorf("this is the error getting the invoice: %v\n", err)
		return
	}
	assert.Equal(t, len(pc), 1)
	assert.Equal(t, c.Count, 0)
	qe := Query{}
	_, _, err = server.store.FilterInvoiceByStatus(qe.userID, qe.page, qe.size, qe.status, qe.startdate, qe.enddate, qe.query, qe.sortColunm, qe.sortDirection)
	if err != nil {
		assert.Error(t, err)
		return
	}
}
