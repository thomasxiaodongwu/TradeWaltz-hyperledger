package main

import (
	"encoding/json"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type LetterOfCredit struct {
	ID        string  `json:"id"`
	InvoiceID string  `json:"invoiceId"`
	BOLID     string  `json:"bolId"`
	Issuer    string  `json:"issuer"`
	Beneficiary string`json:"beneficiary"`
	Amount    float64 `json:"amount"`
	Status    string  `json:"status"`
}

type LCChaincode struct {
	contractapi.Contract
}

func (lc *LCChaincode) RegisterLC(ctx contractapi.TransactionContextInterface, id, issuer, beneficiary, invoiceId, bolId string, amount float64) error {
	obj := LetterOfCredit{ID: id, Issuer: issuer, Beneficiary: beneficiary, InvoiceID: invoiceId, BOLID: bolId, Amount: amount, Status: "REGISTERED"}
	j, _ := json.Marshal(obj)
	if err := ctx.GetStub().PutState(id, j); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("LCRegistered", []byte(id))
}

func (lc *LCChaincode) ApproveLC(ctx contractapi.TransactionContextInterface, id string) error {
	data, _ := ctx.GetStub().GetState(id)
	var obj LetterOfCredit
	_ = json.Unmarshal(data, &obj)
	obj.Status = "APPROVED"
	out, _ := json.Marshal(obj)
	_ = ctx.GetStub().PutState(id, out)
	return ctx.GetStub().SetEvent("LCApproved", []byte(id))
}

func main() {
	cc, _ := contractapi.NewChaincode(new(LCChaincode))
	_ = cc.Start()
}