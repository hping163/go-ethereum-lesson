package query

import (
	"context"
	"fmt"
	"go-ethereum-lesson/client"
	"go-ethereum-lesson/token"
	"log"
	"math"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

/**
 * @Description: 查询区块头信息
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func QueryHeaderByNumber() {
	client := client.GetETHClient()

	header, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(header.Number.String())
	fmt.Println(header.Hash().String())
}

/**
 * @Description: 查询当前最新的区块高度
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 * @LastEditors: 13230
 * @LastEditTime: 2023-08-10 10:20:20
 */
func QueryBlockNumber() {
	client := client.GetETHClient()
	blockNumber, err := client.BlockNumber(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Current block number: ", blockNumber)
}

/**
 * @Description: 查询区块交易信息
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 * @LastEditors: 13230
 * @LastEditTime: 2023-08-10 10:20:20
 */
func QueryTransactionByNumber() {
	client := client.GetETHClient()
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	blockNumber := big.NewInt(5671744)
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	for _, tx := range block.Transactions() {
		fmt.Println(tx.Hash().Hex())        // 0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5
		fmt.Println(tx.Value().String())    // 100000000000000000
		fmt.Println(tx.Gas())               // 21000
		fmt.Println(tx.GasPrice().Uint64()) // 100000000000
		fmt.Println(tx.Nonce())             // 245132
		fmt.Println(tx.Data())              // []
		fmt.Println(tx.To().Hex())          // 0x8F9aFd209339088Ced7Bc0f57Fe08566ADda3587

		if sender, err := types.Sender(types.NewEIP155Signer(chainID), tx); err == nil {
			fmt.Println("sender", sender.Hex()) // 0x2CdA41645F2dBffB852a605E92B185501801FC28
		} else {
			log.Fatal(err)
		}

		receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(receipt.Status) // 1
		fmt.Println(receipt.Logs)   // []
	}

	blockHash := common.HexToHash("0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5")
	count, err := client.TransactionCount(context.Background(), blockHash)
	if err != nil {
		log.Fatal(err)
	}

	for idx := uint(0); idx < count; idx++ {
		tx, err := client.TransactionInBlock(context.Background(), blockHash, idx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tx.Hash().Hex()) // 0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5
	}

	txHash := common.HexToHash("0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5")
	tx, isPending, err := client.TransactionByHash(context.Background(), txHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(isPending)
	fmt.Println(tx.Hash().Hex())
}

/**
 * @Description: 查询区块交易收据
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 * @LastEditors: 13230
 * @LastEditTime: 2023-08-10 10:20:20
 */
func QueryBlockReceipts() {
	client := client.GetETHClient()
	blockNumber := big.NewInt(5671744)
	blockHash := common.HexToHash("0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5")

	receiptByHash, err := client.BlockReceipts(context.Background(), rpc.BlockNumberOrHashWithHash(blockHash, false))
	if err != nil {
		log.Fatal(err)
	}

	receiptsByNum, err := client.BlockReceipts(context.Background(), rpc.BlockNumberOrHashWithNumber(rpc.BlockNumber(blockNumber.Int64())))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(receiptByHash[0] == receiptsByNum[0]) // true

	for _, receipt := range receiptByHash {
		fmt.Println(receipt.Status)                // 1
		fmt.Println(receipt.Logs)                  // []
		fmt.Println(receipt.TxHash.Hex())          // 0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5
		fmt.Println(receipt.TransactionIndex)      // 0
		fmt.Println(receipt.ContractAddress.Hex()) // 0x0000000000000000000000000000000000000000
		break
	}

	txHash := common.HexToHash("0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5")
	receipt, err := client.TransactionReceipt(context.Background(), txHash)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(receipt.Status)                // 1
	fmt.Println(receipt.Logs)                  // []
	fmt.Println(receipt.TxHash.Hex())          // 0x20294a03e8766e9aeab58327fc4112756017c6c28f6f99c7722f4a29075601c5
	fmt.Println(receipt.TransactionIndex)      // 0
	fmt.Println(receipt.ContractAddress.Hex()) // 0x0000000000000000000000000000000000000000
}

/**
 * @Description: 查询ETH余额
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 * @LastEditors: 13230
 * @LastEditTime: 2023-08-10 10:20:20
 */
func QueryEHTBalance() {
	client := client.GetETHClient()
	account := common.HexToAddress("0x16999678059a70B1438A46F523be1A3D1480eE40")
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("wel余额:", balance)

	fbalance := new(big.Float)
	fbalance.SetString(balance.String())
	// 转ETH
	ethBalance := new(big.Float).Quo(fbalance, big.NewFloat(math.Pow10(18)))
	fmt.Println("ETH余额:", ethBalance)

	pendingBalance, err := client.PendingBalanceAt(context.Background(), account)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pending 账户余额:", pendingBalance)
	fPendingBalance := new(big.Float)
	fPendingBalance.SetString(pendingBalance.String())
	// 转ETH
	pendingEthBalance := new(big.Float).Quo(fPendingBalance, big.NewFloat(math.Pow10(18)))
	fmt.Println("pending ETH余额:", pendingEthBalance)
}

/**
 * @Description: 查询代币余额
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 * @LastEditors: 13230
 * @LastEditTime: 2023-08-10 10:20:20
 */
func QueryTokenBalance() {
	client := client.GetETHClient()
	// 代币的合约地址
	tokenAddress := common.HexToAddress("0xEf37CaE9e30CC385fD6f68Ce0a0192268D27Dc0a")

	// 账户地址EOA
	accountAddress := common.HexToAddress("0x38473842e2fd11963F36C5139Ec48166819FC57b")

	// 代币合约实例
	instance, err := token.NewToken(tokenAddress, client)
	if err != nil {
		log.Fatal(err)
	}
	// 查询余额
	balance, err := instance.BalanceOf(&bind.CallOpts{}, accountAddress)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("余额:", balance)
	// 转代币
	fbalance := new(big.Float)
	fbalance.SetString(balance.String())

	tokenBalance := new(big.Float).Quo(fbalance, big.NewFloat(1000000000000000000))
	fmt.Println("代币余额:", tokenBalance)

	// 查询代币名称、符号、小数位数
	name, err := instance.Name(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("名称:", name)
	symbol, err := instance.Symbol(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("符号:", symbol)
	decimals, err := instance.Decimals(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("小数位数:", decimals)
}
