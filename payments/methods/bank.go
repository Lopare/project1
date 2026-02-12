package methods

import (
	"math/rand"
	"fmt"
)

type Bank struct{}

func NewBank() Bank {
	return Bank{}
}


func (c Bank) Pay(usd int) int {
	fmt.Println("Оплата через банк")
	fmt.Println("Размер оплаты:", usd, "$")

	return rand.Int()
}

func (c Bank) Cancel(id int) {
	fmt.Println("Отмена банковской операции! ID:", id)
}