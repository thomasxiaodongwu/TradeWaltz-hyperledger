package main

import (
    "encoding/json"
    "fmt"
    "time"

    "github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type FileContract struct {
    contractapi.Contract
}

type FileRecord struct {
    FileID       string   `json:"file_id"`
    Hash         string   `json:"hash"`
    URI          string   `json:"uri"`
    FileType     string   `json:"file_type"`
    OwnerOrg     string   `json:"owner_org"`
    Status       string   `json:"status"`
    CreatedAt    string   `json:"created_at"`
    LastModified string   `json:"last_modified"`
    Approvers    []string `json:"approvers"`
    Signers      []string `json:"signers"`
    AccessList   []string `json:"access_list"` // 存放有权限的组织列表
}

// utils
func GetInvokerMSP(ctx contractapi.TransactionContextInterface) (string, error) {
    id, err := ctx.GetClientIdentity().GetMSPID()
    if err != nil {
        return "", err
    }
    return id, nil
}

// ========= 文件注册 =========
func (c *FileContract) RegisterFile(ctx contractapi.TransactionContextInterface,
    fileID, hash, uri, ftype string) error {

    invoker, _ := GetInvokerMSP(ctx)
    exists, _ := c.FileExists(ctx, fileID)
    if exists {
        return fmt.Errorf("file already exists: %s", fileID)
    }

    record := FileRecord{
        FileID:       fileID,
        Hash:         hash,
        URI:          uri,
        FileType:     ftype,
        OwnerOrg:     invoker,
        Status:       "REGISTERED",
        CreatedAt:    time.Now().Format(time.RFC3339),
        LastModified: time.Now().Format(time.RFC3339),
        AccessList:   []string{invoker}, // 初始只有自己
    }

    data, _ := json.Marshal(record)
    return ctx.GetStub().PutState(fileID, data)
}

// ========= 文件确认（Approve）=========
func (c *FileContract) ApproveFile(ctx contractapi.TransactionContextInterface, fileID string) error {
    invoker, _ := GetInvokerMSP(ctx)
    rec, err := c.ReadFile(ctx, fileID)
    if err != nil {
        return err
    }

    // 权限校验：必须是Owner或AccessList内组织
    if !c.hasAccess(invoker, rec) && invoker != rec.OwnerOrg {
        return fmt.Errorf("access denied for org %s", invoker)
    }

    rec.Status = "APPROVED"
    rec.Approvers = append(rec.Approvers, invoker)
    rec.LastModified = time.Now().Format(time.RFC3339)

    data, _ := json.Marshal(rec)
    return ctx.GetStub().PutState(fileID, data)
}

// ========= 文件签署/审计 =========
func (c *FileContract) SignOrAuditFile(ctx contractapi.TransactionContextInterface, fileID string) error {
    invoker, _ := GetInvokerMSP(ctx)
    rec, err := c.ReadFile(ctx, fileID)
    if err != nil {
        return err
    }

    // 权限: 审计机构/银行等
    if invoker != "BankOrgMSP" && invoker != "CustomsOrgMSP" && invoker != "AuditorOrgMSP" {
        return fmt.Errorf("org %s not allowed to sign/audit file", invoker)
    }

    rec.Signers = append(rec.Signers, invoker)
    rec.Status = "SIGNED"
    rec.LastModified = time.Now().Format(time.RFC3339)
    data, _ := json.Marshal(rec)
    return ctx.GetStub().PutState(fileID, data)
}

// ========= 文件流转 =========
func (c *FileContract) TransferFile(ctx contractapi.TransactionContextInterface, fileID, newOrg string) error {
    invoker, _ := GetInvokerMSP(ctx)
    rec, err := c.ReadFile(ctx, fileID)
    if err != nil {
        return err
    }

    if invoker != rec.OwnerOrg {
        return fmt.Errorf("only owner org %s can transfer", rec.OwnerOrg)
    }

    rec.OwnerOrg = newOrg
    rec.Status = "TRANSFERRED"
    rec.LastModified = time.Now().Format(time.RFC3339)
    // 同步更新访问权限
    rec.AccessList = appendIfMissing(rec.AccessList, newOrg)

    data, _ := json.Marshal(rec)
    return ctx.GetStub().PutState(fileID, data)
}

// ========= 文件查询 =========
func (c *FileContract) QueryFile(ctx contractapi.TransactionContextInterface, fileID string) (*FileRecord, error) {
    invoker, _ := GetInvokerMSP(ctx)
    rec, err := c.ReadFile(ctx, fileID)
    if err != nil {
        return nil, err
    }

    if !c.hasAccess(invoker, rec) && invoker != rec.OwnerOrg {
        return nil, fmt.Errorf("org %s no permission to read file", invoker)
    }

    return rec, nil
}

// ========= 文件历史 =========
func (c *FileContract) GetHistory(ctx contractapi.TransactionContextInterface, fileID string) ([]FileRecord, error) {
    invoker, _ := GetInvokerMSP(ctx)
    if invoker != "AuditorOrgMSP" && invoker != "CustomsOrgMSP" {
        return nil, fmt.Errorf("org %s no permission to view history", invoker)
    }

    iter, err := ctx.GetStub().GetHistoryForKey(fileID)
    if err != nil {
        return nil, err
    }
    defer iter.Close()

    var history []FileRecord
    for iter.HasNext() {
        res, _ := iter.Next()
        var rec FileRecord
        json.Unmarshal(res.Value, &rec)
        history = append(history, rec)
    }
    return history, nil
}

// ======== 辅助函数 ========
func (c *FileContract) FileExists(ctx contractapi.TransactionContextInterface, fileID string) (bool, error) {
    data, err := ctx.GetStub().GetState(fileID)
    if err != nil {
        return false, err
    }
    return data != nil, nil
}

func (c *FileContract) ReadFile(ctx contractapi.TransactionContextInterface, fileID string) (*FileRecord, error) {
    data, err := ctx.GetStub().GetState(fileID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("file not found: %s", fileID)
    }

    var rec FileRecord
    json.Unmarshal(data, &rec)
    return &rec, nil
}

func (c *FileContract) hasAccess(org string, rec *FileRecord) bool {
    for _, a := range rec.AccessList {
        if a == org {
            return true
        }
    }
    return false
}

func appendIfMissing(slice []string, s string) []string {
    for _, v := range slice {
        if v == s {
            return slice
        }
    }
    return append(slice, s)
}

func main() {
    chaincode, err := contractapi.NewChaincode(new(FileContract))
    if err != nil {
        panic(err)
    }
    if err := chaincode.Start(); err != nil {
        panic(err)
    }
}