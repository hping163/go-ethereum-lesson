package subscribe

import (
	"context"
	"fmt"
	"go-ethereum-lesson/client"
	"log"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

/**
 * @Description: 订阅区块头信息
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func SubscribeHeader() {
	// 获取客户端
	client := client.GetETHClientWS()

	// 定义一个管道
	headerCh := make(chan *types.Header)

	// 订阅头信息
	sub, err := client.SubscribeNewHead(context.Background(), headerCh)
	if err != nil {
		log.Fatal(err)
	}
	// 监听
	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case header := <-headerCh:
			fmt.Println(header.Hash().Hex()) // 0xbc10defa8dda384c96a17640d84de5578804945d347072e091b4e5f390ddea7f
			block, err := client.BlockByHash(context.Background(), header.Hash())
			if err != nil {
				log.Fatal(err)
			}

			fmt.Println(block.Hash().Hex())        // 0xbc10defa8dda384c96a17640d84de5578804945d347072e091b4e5f390ddea7f
			fmt.Println(block.Number().Uint64())   // 3477413
			fmt.Println(block.Time())              // 1529525947
			fmt.Println(block.Nonce())             // 130524141876765836
			fmt.Println(len(block.Transactions())) // 7
		}
	}
}

/**
 * @Description: 订阅事件
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func SubscribeEvent() {
	// 获取客户端
	client := client.GetETHClientWS()
	// 合约地址
	contractAddress := common.HexToAddress("0xA7FDaC712Ee946a4A55D798D9883Fc49EB9e12D7")
	// 构建查询条件
	query := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddress},
	}
	// 定义一个管道
	eventCh := make(chan types.Log)
	// 订阅事件
	sub, err := client.SubscribeFilterLogs(context.Background(), query, eventCh)
	if err != nil {
		log.Fatal(err)
	}
	// 合约ABI
	StoreABI := `[{"inputs":[{"internalType":"string","name":"_version","type":"string"}],"stateMutability":"nonpayable","type":"constructor"},{"anonymous":false,"inputs":[{"indexed":false,"internalType":"bytes32","name":"key","type":"bytes32"},{"indexed":false,"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"ItemSet","type":"event"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"}],"name":"getItem","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"name":"items","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"},{"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"setItem","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"version","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"}]`
	contractABI, err := abi.JSON(strings.NewReader(string(StoreABI)))
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case elog := <-eventCh:
			fmt.Println("区块哈希：", elog.BlockHash.Hex())
			fmt.Println("区块高度：", elog.BlockNumber)
			fmt.Println("交易哈希：", elog.TxHash.Hex())
			event := struct {
				Key   [32]byte
				Value [32]byte
			}{}
			err := contractABI.UnpackIntoInterface(&event, "ItemSet", elog.Data)
			if err != nil {
				log.Fatal(err)
			}

			fmt.Println("事件参数key：", common.Bytes2Hex(event.Key[:]))
			fmt.Println("事件名称：", contractABI.Events["ItemSet"].Name)
			fmt.Println("事件参数value：", common.Bytes2Hex(event.Value[:]))
			var topics []string
			for i := range elog.Topics {
				topics = append(topics, elog.Topics[i].Hex())
			}
			fmt.Println("topics[0]=", topics[0])
			if len(topics) > 1 {
				fmt.Println("index topic:", topics[1:])
			}
		}
	}
}
