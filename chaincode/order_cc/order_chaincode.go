package main

import (
	"encoding/json"
	"fmt"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type Order struct {
	ID         string `json:"id"`
	ContractID string `json:"contractId"`
	Exporter   string `json:"exporter"`
	Importer   string `json:"importer"`
	Items      string `json:"items"`
	DeliveryDate string`json:"deliveryDate"`
	Status     string `json:"status"`
}

type OrderChaincode struct {
	contractapi.Contract
}

// 自动生成订单
func (oc *OrderChaincode) AutoGenerateOrder(ctx contractapi.TransactionContextInterface, contractId, items, deliveryDate string) error {
	order := Order{
		ID: "ORDER-" + contractId,
		ContractID: contractId, Items: items, DeliveryDate: deliveryDate,
		Status: "CREATED",
	}
	bytes, _ := json.Marshal(order)
	if err := ctx.GetStub().PutState(order.ID, bytes); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("OrderCreated", []byte(order.ID))
}

// 确认订单
func (oc *OrderChaincode) ConfirmOrder(ctx contractapi.TransactionContextInterface, id string) error {
	data, _ := ctx.GetStub().GetState(id)
	if data == nil {
		return fmt.Errorf("order not found")
	}
	var o Order
	_ = json.Unmarshal(data, &o)
	o.Status = "CONFIRMED"
	out, _ := json.Marshal(o)
	err := ctx.GetStub().PutState(id, out)
	if err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("OrderConfirmed", []byte(id))
}

func main() {
	cc, err := contractapi.NewChaincode(&OrderChaincode{})
	if err != nil {
		panic(err.Error())
	}
	if err := cc.Start(); err != nil {
		panic(err.Error())
	}
}