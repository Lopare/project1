package payments

type PaymentMethod interface{
	Pay(usd int) int
	Cancel(id int)
}


type PaymentModule struct{
	// как сохранять информацию об оплатах ?
	// map
	paymentsInfo map[int]PaymentInfo
	paymentMethod PaymentMethod
}

func NewPaymentModule(paymentMethod PaymentMethod) *PaymentModule {
	return &PaymentModule{
		paymentsInfo: map[int]PaymentInfo{},
		paymentMethod: paymentMethod,
	}
}
// метод Pay:
// будет принимать описание проводимой оплаты
// сумма оплаты
// Возвращает:
// ID проведенной операции
func (p PaymentModule) Pay(description string, usd int) int {

	id := p.paymentMethod.Pay(usd)

	info := PaymentInfo{
		Description: description,
		Usd: usd,
		Canceled: false,
	}
	// проводит оплату
	// получать айди проведенной оплаты 
	// созраняет информацию о проведенной операции 
	// возвращать айди проведенной оплаты 
	p.paymentsInfo[id] = info
	return id
	
}

// метод Cancel:
// id операции
// ничего не возвращает
func (p *PaymentModule) Cancel(id int)  {

	info, ok := p.paymentsInfo[id]
	if !ok {
		return
	}

	p.paymentMethod.Cancel(id)

	info.Canceled = true

	p.paymentsInfo[id] = info
}

// метод info :
// принимает id операции
// возвращает о проведенной операции
func (p *PaymentModule) Info(id int) PaymentInfo {
	info, ok := p.paymentsInfo[id] 
	if !ok {
		return PaymentInfo{}
	}

	return info
	
}

// метод AllInfo:
// ничего не принимает
// возвращает о всех проведенных операциях
func (p *PaymentModule) AllInfo() map[int]PaymentInfo {
	tempMap := make(map[int]PaymentInfo, len(p.paymentsInfo))
	for k, v := range p.paymentsInfo {
		tempMap[k] = v
	}
	return tempMap

}