package main

import (
	"encoding/json"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type Declaration struct {
	ID      string `json:"id"`
	BOLID   string `json:"bolId"`
	Exporter string `json:"exporter"`
	Status  string `json:"status"`
}

type CustomsChaincode struct {
	contractapi.Contract
}

func (c *CustomsChaincode) CreateDeclaration(ctx contractapi.TransactionContextInterface, id, bolId, exporter string) error {
	obj := Declaration{ID: id, BOLID: bolId, Exporter: exporter, Status: "SUBMITTED"}
	b, _ := json.Marshal(obj)
	_ = ctx.GetStub().PutState(id, b)
	return ctx.GetStub().SetEvent("CustomsSubmitted", []byte(id))
}

func (c *CustomsChaincode) ApproveDeclaration(ctx contractapi.TransactionContextInterface, id string) error {
	data, _ := ctx.GetStub().GetState(id)
	var d Declaration
	_ = json.Unmarshal(data, &d)
	d.Status = "APPROVED"
	j, _ := json.Marshal(d)
	_ = ctx.GetStub().PutState(id, j)
	return ctx.GetStub().SetEvent("CustomsApproved", []byte(id))
}

func main() {
	cc, _ := contractapi.NewChaincode(new(CustomsChaincode))
	_ = cc.Start()
}