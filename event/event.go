package event

import (
	"context"
	"fmt"
	"go-ethereum-lesson/client"
	"go-ethereum-lesson/store"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// 查询事件
func QueryEvent() {
	client := client.GetETHClient()

	// 构建查询条件
	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(9171277),
		Addresses: []common.Address{common.HexToAddress("0xA7FDaC712Ee946a4A55D798D9883Fc49EB9e12D7")},
	}

	// 执行查询
	events, err := client.FilterLogs(context.Background(), query)
	if err != nil {
		log.Fatal(err)
	}
	// 获取合约ABI
	contractABI, err := abi.JSON(strings.NewReader(store.StoreABI))
	if err != nil {
		log.Fatal(err)
	}
	// 遍历事件
	for _, event := range events {
		fmt.Println(event.BlockHash.Hex())
		result := struct {
			Key   [32]byte
			Value [32]byte
		}{}
		err := contractABI.UnpackIntoInterface(&result, "ItemSet", event.Data)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("KEY:", common.Bytes2Hex(result.Key[:]))
		fmt.Println("VALUE:", common.Bytes2Hex(result.Value[:]))

		var topics []string
		for i := range event.Topics {
			topics = append(topics, event.Topics[i].Hex())
		}
		fmt.Println("topics[0]=", topics[0]) // 0xe79e73da417710ae99aa2088575580a60415d359acfad9cdd3382d59c80281d4
		if len(topics) > 1 {
			fmt.Println("indexed topics:", topics[1:])
		}
	}
	eventSignature := []byte("ItemSet(bytes32,bytes32)")
	hash := crypto.Keccak256Hash(eventSignature)
	fmt.Println("signature topics=", hash.Hex())
}


