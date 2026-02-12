package methods

import (
	"math/rand"
	"fmt"
)

type PayPall struct{}

func NewPayPall() PayPall {
	return PayPall{}
}


func (c PayPall) Pay(usd int) int {
	fmt.Println("Оплата через Paypall")
	fmt.Println("Размер оплаты:", usd, "usd")

	return rand.Int()
}

func (c PayPall) Cancel(id int) {
	fmt.Println("Отмена операции PayPall! ID:", id)
}