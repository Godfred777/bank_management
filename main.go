package main

import (
	"Godfred777/bank_management/accounts"
	"Godfred777/bank_management/interests"
	"fmt"
)

func main() {

	fmt.Println("Welcome to Go Banking Management System")

	accounts := accounts.Account{
		AccountNumber: "123456789",
		AccountHolder: "John Doe",
		Balance:       5000,
	}

	accounts.Deposit(1500)
	accounts.Withdraw(2000)

	accountNumber, accountHolder, balance := accounts.GetAccountInfo()
	fmt.Printf("Account Number: %s\nAccount Holder: %s\nBalance: %.2f\n", accountNumber, accountHolder, balance)

	calculator := interests.CompoundInterestCalculator{
		Principal: accounts.Balance,
		Rate:      5,
		Time:      3,
	}
	calculator.CompoundInterest()

}
