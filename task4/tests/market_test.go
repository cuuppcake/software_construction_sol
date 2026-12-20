package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type response struct {
	ID      string
	Status  string
	Balance int64
}

func user(t *testing.T) string {
	t.Helper()
	if os.Getenv("MARKET_TEST") != "1" {
		t.Skip("для проверки запустите Compose и задайте MARKET_TEST=1")
	}
	return uuid.NewString()
}

func call(t *testing.T, user, method, path, body string, code int, target any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:8080"+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-User-ID", user)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != code {
		t.Fatalf("%s %s: получен %d вместо %d", method, path, res.StatusCode, code)
	}
	if target != nil {
		if err = json.NewDecoder(res.Body).Decode(target); err != nil {
			t.Fatal(err)
		}
	}
}

func post(t *testing.T, u, path string, amount int, code int) response {
	t.Helper()
	var result response
	call(t, u, "POST", path, fmt.Sprintf(`{"amount":%d}`, amount), code, &result)
	return result
}

func waitStatus(t *testing.T, u, id string) string {
	t.Helper()
	for range 150 {
		var result response
		call(t, u, "GET", "/orders/"+id+"/status", "", 200, &result)
		if result.Status != "NEW" {
			return result.Status
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("заказ не обработан")
	return ""
}

func checkBalance(t *testing.T, u string, want int64) {
	t.Helper()
	var result response
	call(t, u, "GET", "/accounts/balance", "", 200, &result)
	if result.Balance != want {
		t.Fatalf("баланс %d вместо %d", result.Balance, want)
	}
}

func TestOrders(t *testing.T) {
	u := user(t)
	call(t, u, "POST", "/accounts", "", 201, nil)
	call(t, u, "POST", "/accounts", "", 409, nil)
	post(t, u, "/accounts/top-ups", 10000, 200)
	post(t, u, "/accounts/top-ups", -1, 400)
	post(t, u, "/orders", 0, 400)
	first := post(t, u, "/orders", 8000, 201)
	second := post(t, u, "/orders", 8000, 201)
	if first.Status != "NEW" || second.Status != "NEW" {
		t.Fatal("неверный начальный статус")
	}
	a, b := waitStatus(t, u, first.ID), waitStatus(t, u, second.ID)
	if !(a == "FINISHED" && b == "CANCELLED" || b == "FINISHED" && a == "CANCELLED") {
		t.Fatalf("статусы %s и %s", a, b)
	}
	checkBalance(t, u, 2000)
	var list []response
	call(t, u, "GET", "/orders", "", 200, &list)
	if len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Fatal("ошибка в списке заказов")
	}
	call(t, user(t), "GET", "/orders/"+first.ID+"/status", "", 404, nil)
	call(t, "", "GET", "/orders", "", 400, nil)
}

func TestNoAccount(t *testing.T) {
	u := user(t)
	call(t, u, "GET", "/accounts/balance", "", 404, nil)
	order := post(t, u, "/orders", 100, 201)
	if waitStatus(t, u, order.ID) != "CANCELLED" {
		t.Fatal("прошла оплата без счёта")
	}
}

func TestParallelOperations(t *testing.T) {
	u := user(t)
	call(t, u, "POST", "/accounts", "", 201, nil)
	post(t, u, "/accounts/top-ups", 10000, 200)
	t.Run("операции", func(t *testing.T) {
		for i := range 12 {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				t.Parallel()
				order := post(t, u, "/orders", 200, 201)
				post(t, u, "/accounts/top-ups", 50, 200)
				if waitStatus(t, u, order.ID) != "FINISHED" {
					t.Fatal("отказ при достаточном балансе")
				}
			})
		}
	})
	checkBalance(t, u, 8200)
}
