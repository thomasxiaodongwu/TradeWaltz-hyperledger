package main

import (
	"encoding/json"
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type AuditReport struct {
	ID       string   `json:"id"`
	Contract string   `json:"contract"`
	Files    []string `json:"files"`
	Status   string   `json:"status"`
}

type AuditChaincode struct {
	contractapi.Contract
}

// 审计链码，仅允许 AuditOrg 写入报告
type AuditReport struct {
	ID       string   `json:"id"`
	Summary  string   `json:"summary"`
	References []string `json:"references"`
	Status   string   `json:"status"`
}

type AuditChaincode struct {
	contractapi.Contract
}

func (a *AuditChaincode) GenerateAuditReport(ctx contractapi.TransactionContextInterface, id string, filesJSON string) error {
	var files []string
	_ = json.Unmarshal([]byte(filesJSON), &files)
	obj := AuditReport{ID: id, Files: files, Status: "GENERATED"}
	b, _ := json.Marshal(obj)
	if err := ctx.GetStub().PutState(id, b); err != nil {
		return err
	}
	return ctx.GetStub().SetEvent("AuditGenerated", []byte(id))
}

// onlyAuditOrg: 假设通过 ClientMSPID 检查
func (a *AuditChaincode) GenerateSummary(ctx contractapi.TransactionContextInterface, id, summary, refsJSON string) error {
	client, _ := ctx.GetClientIdentity().GetMSPID()
	if client != "AuditOrg" {
		return fmt.Errorf("access denied: only AuditOrg can write audit data")
	}
	var refs []string
	_ = json.Unmarshal([]byte(refsJSON), &refs)
	r := AuditReport{ID: id, Summary: summary, References: refs, Status: "ARCHIVED"}
	b, _ := json.Marshal(r)
	return ctx.GetStub().PutState(id, b)
}

// 监管方/观察节点可查询
func (a *AuditChaincode) ReadReport(ctx contractapi.TransactionContextInterface, id string) (*AuditReport, error) {
	data, _ := ctx.GetStub().GetState(id)
	if data == nil {
		return nil, fmt.Errorf("report not found")
	}
	var val AuditReport
	_ = json.Unmarshal(data, &val)
	return &val, nil
}

func main() {
	cc, _ := contractapi.NewChaincode(new(AuditChaincode))
	_ = cc.Start()
}