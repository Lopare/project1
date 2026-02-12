package main

import (
	"fmt"
	"study/payments"
	"study/payments/methods"
)

func main() {
	method := methods.NewCrypto()

	paymentModule := payments.NewPaymentModule(method)

	paymentModule.Pay("Бургер", 50)
	paymentModule.Pay("Iphone", 10000)
	paymentModule.Pay("PlayStation", 50000)

	allInfo := paymentModule.AllInfo()

	fmt.Println("Все наши оплаты", allInfo)
}