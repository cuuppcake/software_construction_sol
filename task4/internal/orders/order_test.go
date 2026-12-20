package orders_test

import (
	"testing"

	"vyshmarket/internal/orders"
)

func TestNewOrder(t *testing.T) {
	o, err := orders.NewOrder("anna", 100, "книга")
	if err != nil {
		t.Fatal(err)
	}
	if o.ID() == "" || o.UserID() != "anna" || o.Description() != "книга" || o.Amount() != 100 || o.Status() != orders.New {
		t.Fatal("неверные данные нового заказа")
	}
}

func TestInvalidOrder(t *testing.T) {
	for _, amount := range []int64{0, -1} {
		if _, err := orders.NewOrder("anna", amount, ""); err == nil {
			t.Errorf("принята сумма %d", amount)
		}
	}
	if _, err := orders.NewOrder(" ", 10, ""); err == nil {
		t.Fatal("принят заказ без пользователя")
	}
}
