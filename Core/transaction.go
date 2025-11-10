package core
import {
	"crypto/ecdsa"
    "crypto/rand"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "time"
}
// Transaction 交易结构
type Transaction struct {
    ID          string        `json:"id"`
    Vin         []TXInput     `json:"vin"`   // 交易输入
    Vout        []TXOutput    `json:"vout"`  // 交易输出
    Timestamp   int64         `json:"timestamp"`
    Fee         uint64        `json:"fee"`   // 交易费
}
// TXInput 交易输入
type TXInput struct {
	Txid      string `json:"txid"`    // 引用交易的ID
    Vout      int    `json:"vout"`    // 引用输出的索引
    Signature string `json:"signature"` // 数字签名
    PubKey    string `json:"pub_key"`  // 公钥（未哈希）
}
// TXOutput 交易输出
type TXOutput struct {
    Value      uint64 `json:"value"`    // 金额
    PubKeyHash string `json:"pub_key_hash"` // 公钥哈希（锁定脚本）
}

// NewCoinbaseTX 创建Coinbase交易（矿工奖励）
func NewCoinbaseTX(to , data string, blockReward uint64) *Transaction {
	if data == "" {
		data = fmt.Sprintf("奖励给矿工: %s", to)
	}
	txin :=TXInput{
		Txid:   "",// Coinbase交易没有输入
		Vout:   -1,
		Signature: "",
		PubKey:   data,
	}
	txout :=TXOutput{
		Value:   blockReward,
		PubKeyHash: to,
	}
	tx :=&Transaction{
		ID:    "",
		Vin:   []TXInput{txin},
		Vout:  []TXOutput{txout},
		Timestamp: time.Now().Unix(),
		fee:     0,
	}
	tx.ID = tx.CalculateHash()
	return tx
}
// NewUTXOTransaction 创建普通交易
func NewUTXOTransaction(from, to string, amount uint64, utxoSet *UTXOSet, privKey ecdsa.PrivateKey) (*Transaction, error){
	var inputs []TXInput
	var outputs []TXOutput
	// 查找可用的UTXO
	acc, validOutputs := utxoSet.FindSpendableOutputs(from, amount)
	if acc < amount {
		return nil, fmt.Errorf("余额不足: 需要 %d, 拥有 %d"，amount, acc)
	}
	// 构建输入
	// 构建输出
	// 找零
	// 签名交易
}
// CalculateHash 计算交易哈希
