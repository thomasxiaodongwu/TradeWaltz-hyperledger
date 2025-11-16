package main

import (
	"encoding/json"
	"fmt"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type BillOfLading struct {
	ID         string `json:"id"`
	InvoiceID  string `json:"invoiceId"`
	Exporter   string `json:"exporter"`
	Carrier    string `json:"carrier"`
	OwnerOrg   string `json:"ownerOrg"`
	Status     string `json:"status"`
	Hash       string `json:"hash"`
}

type BOLChaincode struct {
	contractapi.Contract
}

func (b *BOLChaincode) RegisterBOL(ctx contractapi.TransactionContextInterface, id, invoiceId, exporter, carrier, hash string) error {
	bol := BillOfLading{
		ID: id, InvoiceID: invoiceId, Exporter: exporter,
		Carrier: carrier, OwnerOrg: carrier, Status: "REGISTERED", Hash: hash,
	}
	data, _ := json.Marshal(bol)
	if err := ctx.GetStub().PutState(id, data); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("BOLRegistered", []byte(id))
}

func (b *BOLChaincode) ApproveBOL(ctx contractapi.TransactionContextInterface, id string) error {
	data, _ := ctx.GetStub().GetState(id)
	if data == nil {
		return fmt.Errorf("bol not found")
	}
	var bol BillOfLading
	_ = json.Unmarshal(data, &bol)
	bol.Status = "APPROVED"
	out, _ := json.Marshal(bol)
	_ = ctx.GetStub().PutState(id, out)
	return ctx.GetStub().SetEvent("BOLApproved", []byte(id))
}

func main() {
	cc, _ := contractapi.NewChaincode(new(BOLChaincode))
	_ = cc.Start()
}