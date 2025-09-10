package main

import (
	"go-ethereum-lesson/deploy"
	"go-ethereum-lesson/subscribe"
)

func main() {
	// 查询区块头信息
	// query.QueryHeaderByNumber()
	// 查询当前最新的区块高度
	// query.QueryBlockNumber()

	// 查询交易信息
	// query.QueryTransactionByNumber()
	// 查询区块交易收据
	// query.QueryBlockReceipts()

	// 创建一个钱包
	// create.CreateWallet()
	// 发送ETH交易
	// transaction.SendETHTransaction()
	// 代币交易
	// transaction.SendTokenTransaction()

	// 查询ETH余额
	// query.QueryEHTBalance()
	// 查询代币余额
	// query.QueryTokenBalance()

	// 订阅区块头信息
	// subscribe.SubscribeHeader()

	// 部署合约
	// deploy.DeployStore()
	// ethclient方式部署
	// deploy.DeployOfTransactionWay()
	// 加载合约
	// deploy.LoadContractByAddress()
	// 执行合约
	deploy.ExecuteContract()
	// ethclient + abi调用合约
	// deploy.EthclientAbiCall()
	// 无abi调用合约
	// deploy.ExecuteContractUNabi()

	// 查询合约事件
	// event.QueryEvent()
	// 订阅合约事件
	subscribe.SubscribeEvent()
}
