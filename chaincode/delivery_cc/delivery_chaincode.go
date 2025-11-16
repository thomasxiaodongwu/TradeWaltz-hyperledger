package main

import (
	"encoding/json"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type Delivery struct {
	ID        string `json:"id"`
	BOLID     string `json:"bolId"`
	Receiver  string `json:"receiver"`
	Status    string `json:"status"`
}

type DeliveryChaincode struct {
	contractapi.Contract
}

func (d *DeliveryChaincode) ConfirmDelivery(ctx contractapi.TransactionContextInterface, id, bolId, receiver string) error {
	obj := Delivery{ID: id, BOLID: bolId, Receiver: receiver, Status: "RECEIVED"}
	b, _ := json.Marshal(obj)
	_ = ctx.GetStub().PutState(id, b)
	return ctx.GetStub().SetEvent("DeliveryConfirmed", []byte(id))
}

func main() {
	cc, _ := contractapi.NewChaincode(new(DeliveryChaincode))
	_ = cc.Start()
}