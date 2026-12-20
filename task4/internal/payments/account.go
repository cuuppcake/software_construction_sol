package payments

import "errors"

var (
	ErrExists   = errors.New("у пользователя уже есть счёт")
	ErrMissing  = errors.New("счёт не найден")
	ErrAmount   = errors.New("сумма пополнения должна быть положительной")
	ErrOverflow = errors.New("превышен допустимый баланс")
	ErrUser     = errors.New("укажите пользователя")
)

type Account struct {
	userID  string
	balance int64
}

func NewAccount(userID string, balance int64) *Account {
	return &Account{userID: userID, balance: balance}
}

func (a *Account) UserID() string { return a.userID }
func (a *Account) Balance() int64 { return a.balance }
