package main

import (
	"encoding/json"
	"fmt"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// 合同结构体
type Contract struct {
	ID         string `json:"id"`
	Exporter   string `json:"exporter"`
	Importer   string `json:"importer"`
	Goods      string `json:"goods"`
	Amount     float64`json:"amount"`
	Currency   string `json:"currency"`
	Status     string `json:"status"`
	OrderLinked string `json:"orderLinked"`
	Timestamp  string `json:"timestamp"`
}

type ContractChaincode struct {
	contractapi.Contract
}

// 创建合同
func (c *ContractChaincode) RegisterContract(ctx contractapi.TransactionContextInterface, id, exporter, importer, goods, currency, amount, timestamp string) error {
	val := Contract{
		ID: id, Exporter: exporter, Importer: importer, Goods: goods,
		Currency: currency, Status: "REGISTERED", Timestamp: timestamp,
	}
	jsonBytes, _ := json.Marshal(val)
	return ctx.GetStub().PutState(id, jsonBytes)
}

// 批准合同
func (c *ContractChaincode) ApproveContract(ctx contractapi.TransactionContextInterface, id string) error {
	data, _ := ctx.GetStub().GetState(id)
	if data == nil {
		return fmt.Errorf("contract not found")
	}
	var contract Contract
	_ = json.Unmarshal(data, &contract)
	contract.Status = "APPROVED"
	out, _ := json.Marshal(contract)
	err := ctx.GetStub().PutState(id, out)
	if err != nil {
		return err
	}
	// 发出事件：合同被批准，供自动化模块监听生成订单
	return ctx.GetStub().SetEvent("ContractApproved", []byte(id))
}

// 查询合同
func (c *ContractChaincode) ReadContract(ctx contractapi.TransactionContextInterface, id string) (*Contract, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil || data == nil {
		return nil, fmt.Errorf("contract not found")
	}
	var resp Contract
	_ = json.Unmarshal(data, &resp)
	return &resp, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&ContractChaincode{})
	if err != nil {
		panic(err.Error())
	}
	if err := chaincode.Start(); err != nil {
		panic(err.Error())
	}
}