package payments_test

import (
	"context"
	"testing"

	"vyshmarket/internal/payments"
)

type FakeAccounts struct{ calls int }

func (f *FakeAccounts) Create(context.Context, string) error { return nil }
func (f *FakeAccounts) Get(context.Context, string) (*payments.Account, error) {
	return nil, payments.ErrMissing
}
func (f *FakeAccounts) TopUp(_ context.Context, user string, amount int64) (*payments.Account, error) {
	f.calls++
	return payments.NewAccount(user, amount), nil
}

func TestRejectedTopUp(t *testing.T) {
	store := &FakeAccounts{}
	service := payments.NewService(store)
	for _, amount := range []int64{0, -100} {
		if _, err := service.TopUp(t.Context(), "anna", amount); err != payments.ErrAmount {
			t.Errorf("принята сумма %d", amount)
		}
	}
	if store.calls != 0 {
		t.Fatal("некорректное пополнение попало в базу")
	}
}

func TestNewAccountBalance(t *testing.T) {
	account, err := payments.NewService(&FakeAccounts{}).Create(t.Context(), "anna")
	if err != nil {
		t.Fatal(err)
	}
	if account.Balance() != 0 || account.UserID() != "anna" {
		t.Fatal("неверные данные счёта")
	}
}
