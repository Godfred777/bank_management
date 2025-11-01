package accounts

type Account struct {
	AccountNumber string
	AccountHolder string
	Balance       float64
}

func (a *Account) Deposit(amount float64) float64 {
	a.Balance += amount
	return a.Balance
}

func (a *Account) Withdraw(amount float64) float64 {
	if amount > a.Balance {
		return a.Balance
	}
	a.Balance -= amount
	return a.Balance
}

func (a *Account) GetBalance() float64 {
	return a.Balance
}

func (a *Account) GetAccountInfo() (string, string, float64) {
	return a.AccountNumber, a.AccountHolder, a.Balance
}
