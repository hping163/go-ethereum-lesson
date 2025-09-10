package client

import (
	"log"

	"github.com/ethereum/go-ethereum/ethclient"
)

// 获取客户端
func GetETHClient() *ethclient.Client {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/YOUR_INFURA_PROJECT_ID")
	if err != nil {
		log.Fatal(err)
	}
	return client
}

func GetETHClientWS() *ethclient.Client {
	client, err := ethclient.Dial("wss://sepolia.infura.io/ws/v3/YOUR_INFURA_PROJECT_ID")
	if err != nil {
		log.Fatal(err)
	}
	return client
}
