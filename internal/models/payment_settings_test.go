package models

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentSettingValdate(t *testing.T) {
	testcases := []struct {
		name     string
		PSetting *PaymentSetting
		Err      error
	}{
		{
			name: "OK",
			PSetting: &PaymentSetting{
				Country: "Nepal",
				State:   "Bagmati",
				City:    "Kathmandu",
				Street:  "test",
			},
			Err: nil,
		},
		// {
		// 	name: "CityError",
		// 	PSetting: &PaymentSetting{
		// 		Country: "Nepal",
		// 		State:   "Bagmati",
		// 		City:    "$abc *",
		// 		Street:  "test",
		// 	},
		// 	Err: errors.New("alphabetic character only"),
		// },
		// {
		// 	name: "StreetError",
		// 	PSetting: &PaymentSetting{
		// 		Country: "Nepal",
		// 		State:   "Bagmati",
		// 		City:    "Kathmandu",
		// 		Street:  "&&&abc#",
		// 	},
		// 	Err: errors.New("alphabetic character only"),
		// },
	}
	for i := range testcases {
		tc := testcases[i]
		t.Run(tc.name, func(t *testing.T) {
			err := tc.PSetting.Validate()
			require.Equal(t, err, tc.Err)
		})
	}
}

func TestSavePaymentSetting(t *testing.T) {
	user := User{
		FirstName:      "testa",
		LastName:       "testb",
		Email:          "test@test.com",
		AddressUpdated: true,
	}
	paymentsetting := PaymentSetting{
		UserID:     1,
		User:       &user,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "44600",
		Promocode:  "NewYear2021",
	}
	paymentsetting.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "country", "state", "city", "street", "postal_code", "promocode", "CreatedAt", "UpdatedAt"}).AddRow(1, paymentsetting.UserID, paymentsetting.Country, paymentsetting.State, paymentsetting.City, paymentsetting.Street, paymentsetting.PostalCode, paymentsetting.Promocode, time.Now(), time.Now()))
	server.Mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE`)).WillReturnResult(sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`INSERT`)).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	server.Mock.ExpectCommit()
	server.Mock.ExpectBegin()
	server.Mock.MatchExpectationsInOrder(false)
	_, err := server.store.CreatePaymentSetting(paymentsetting)
	if err != nil {
		t.Errorf("this is the error getting the Payment Setting: %v\n", err)
		return
	}
}

func TestFindAllPaymentSetting(t *testing.T) {
	var testpaymentsettings []PaymentSetting
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "debit", "Credit", "balance", "invoice_id", "transaction_id", "created_at", "updated_at"}).AddRow(1, 1, 500, 500, 0, 1, 1, time.Now(), time.Now()))
	testpaymentsettings, err = server.store.FindAllPaymentSetting()
	if err != nil {
		t.Errorf("this is the error getting the users: %v\n", err)
		return
	}
	_, err = server.store.FindAllPaymentSetting()

	assert.Equal(t, len(testpaymentsettings), 1)
}

func TestFindPromocode(t *testing.T) {
	paymentsetting := PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "44600",
		Promocode:  "Newyearoffer",
	}
	paymentsetting.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "country", "state", "city", "street", "postal_code", "promocode", "CreatedAt", "UpdatedAt"}).AddRow(1, 1, "Nepal", "Bagmati", "Kathmandu", "Lainchour", "44600", "Newyearoffer", time.Now(), time.Now()))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	paymentsetting0, err := paymentsetting.FindPromocode(server.DB)
	if err != nil {
		t.Errorf("this is the error getting one promocode: %v\n", err)
		return
	}
	ps := PaymentSetting{}
	_, err = ps.FindPromocode(server.DB)
	if err != nil {
		assert.Error(t, err)
		return
	}
	assert.Equal(t, paymentsetting0.ID, paymentsetting.ID)
}

func TestUpdatePaymentSetting(t *testing.T) {
	paymentsetting := PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "44600",
		Promocode:  "New year offer",
	}
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "country", "state", "city", "street", "postal_code", "promocode", "CreatedAt", "UpdatedAt"}).AddRow(1, paymentsetting.UserID, paymentsetting.Country, paymentsetting.State, paymentsetting.City, paymentsetting.Street, paymentsetting.PostalCode, paymentsetting.Promocode, time.Now(), time.Now()))
	server.Mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE`)).WillReturnResult(sqlmock.NewResult(0, 1))
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "country", "state", "city", "street", "postal_code", "promocode", "CreatedAt", "UpdatedAt"}).AddRow(1, 2, "India", "UtterPardesh", "Delhi", "delhi", "55600", "New year offer", time.Now(), time.Now()))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	paymentsetting.ID = 1
	updatedInvoice, err := server.store.UpdatePaymentSetting(paymentsetting)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	assert.Equal(t, updatedInvoice.UserID, paymentsetting.UserID)
	assert.Equal(t, updatedInvoice.Country, paymentsetting.Country)
}

func TestDeletePaymentSetting(t *testing.T) {
	paymentsetting := PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "44600",
		Promocode:  "New year offer",
	}
	server.Mock.ExpectBegin()
	server.Mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "country", "state", "city", "street", "postal_code", "promocode", "CreatedAt", "UpdatedAt"}).AddRow(1, paymentsetting.UserID, paymentsetting.Country, paymentsetting.State, paymentsetting.City, paymentsetting.Street, paymentsetting.PostalCode, paymentsetting.PostalCode, time.Now(), time.Now()))
	server.Mock.ExpectExec(regexp.QuoteMeta(
		`UPDATE`)).WillReturnResult(sqlmock.NewResult(0, 1))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	id, err := server.store.DeletePaymentSetting(paymentsetting.ID)
	if err != nil {
		t.Errorf("this is the error updating the user: %v\n", err)
		return
	}
	assert.Equal(t, int64(id), int64(1))
}

func TestFindPaymentSettingByID(t *testing.T) {
	paymentsetting := PaymentSetting{
		UserID:     1,
		Country:    "Nepal",
		State:      "Bagmati",
		City:       "Kathmandu",
		Street:     "Lainchour",
		PostalCode: "44600",
		Promocode:  "Newyearoffer",
	}
	paymentsetting.ID = 1
	server.Mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "country", "state", "city", "street", "postal_code", "promocode", "CreatedAt", "UpdatedAt"}).AddRow(1, 1, "Nepal", "Bagmati", "Kathmandu", "Lainchour", "44600", "Newyearoffer", time.Now(), time.Now()))
	server.Mock.ExpectCommit()
	server.Mock.MatchExpectationsInOrder(false)
	paymentsetting0, err := server.store.FindByIdPaymentSetting(paymentsetting.ID)
	if err != nil {
		t.Errorf("this is the error getting one user: %v\n", err)
		return
	}
	assert.Equal(t, paymentsetting0.ID, paymentsetting.ID)
}
