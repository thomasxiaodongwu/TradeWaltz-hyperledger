package main

import (
	"encoding/json"
	"fmt"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type Invoice struct {
	ID        string  `json:"id"`
	OrderID   string  `json:"orderId"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Status    string  `json:"status"`
	Hash      string  `json:"hash"`
}

type InvoiceChaincode struct {
	contractapi.Contract
}

// 发票公共部分
type InvoicePublic struct {
	ID        string `json:"id"`
	OrderID   string `json:"orderId"`
	Currency  string `json:"currency"`
	Status    string `json:"status"`
	Hash      string `json:"hash"`
}

// 发票私有部分
type InvoicePrivate struct {
	Amount float64 `json:"amount"`
	Tax    float64 `json:"tax"`
}

type InvoiceChaincode struct {
	contractapi.Contract
}

// 写入私有数据集合
func (ic *InvoiceChaincode) RegisterInvoice(ctx contractapi.TransactionContextInterface, id, orderId, currency, hash string, amount, tax float64) error {
	pub := &InvoicePublic{
		ID: id, OrderID: orderId, Currency: currency, Hash: hash, Status: "REGISTERED",
	}
	pubBytes, _ := json.Marshal(pub)
	// Put 公共数据到账本
	if err := ctx.GetStub().PutState(id, pubBytes); err != nil {
		return err
	}
	// Put 私有数据到集合
	priv := &InvoicePrivate{Amount: amount, Tax: tax}
	privBytes, _ := json.Marshal(priv)
	if err := ctx.GetStub().PutPrivateData("InvoicePrivateData", id, privBytes); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("InvoiceRegistered", []byte(id))
}

// 读取私有数据，需要组织在 policy 集合内
func (ic *InvoiceChaincode) ReadPrivateInvoice(ctx contractapi.TransactionContextInterface, id string) (*InvoicePrivate, error) {
	data, err := ctx.GetStub().GetPrivateData("InvoicePrivateData", id)
	if err != nil || data == nil {
		return nil, fmt.Errorf("no access or data not found")
	}
	var val InvoicePrivate
	_ = json.Unmarshal(data, &val)
	return &val, nil
}


func (ic *InvoiceChaincode) ApproveInvoice(ctx contractapi.TransactionContextInterface, id string) error {
	data, _ := ctx.GetStub().GetState(id)
	if data == nil {
		return fmt.Errorf("invoice not found")
	}
	var inv Invoice
	_ = json.Unmarshal(data, &inv)
	inv.Status = "APPROVED"
	b, _ := json.Marshal(inv)
	if err := ctx.GetStub().PutState(id, b); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("InvoiceApproved", []byte(id))
}

func main() {
	cc, _ := contractapi.NewChaincode(&InvoiceChaincode{})
	_ = cc.Start()
}