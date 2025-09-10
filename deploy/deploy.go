package deploy

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"go-ethereum-lesson/client"
	"go-ethereum-lesson/store"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

/**
 * @Description: 获取私钥
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func getPrivateKey() *ecdsa.PrivateKey {
	// 私钥
	privateKey, err := crypto.HexToECDSA("YOUR_PRIVATE_KEY")
	if err != nil {
		log.Fatal(err)
	}
	return privateKey
}

/**
 * @Description: 部署合约
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func DeployStore() {
	client := client.GetETHClient()
	// 私钥
	privateKey := getPrivateKey()

	// 从私钥中提取公钥
	publicKey := privateKey.Public()
	// 从公钥中提取地址
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// 获取nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 获取gasPrice
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 获取区块ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// 创建一个交易
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	auth.Nonce = big.NewInt(int64(nonce))
	auth.GasPrice = gasPrice
	auth.GasLimit = 3000000
	auth.Value = big.NewInt(0)

	address, tx, _, err := store.DeployStore(auth, client, "1.0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("合约地址", address)
	fmt.Println("合约地址：", address.Hex())
	fmt.Println("交易哈希：", tx.Hash().Hex())

}

/**
 * @Description: 部署合约-交易方式
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func DeployOfTransactionWay() {
	client := client.GetETHClient()
	// 私钥
	privateKey := getPrivateKey()

	// 从私钥中提取公钥
	publicKey := privateKey.Public()
	// 从公钥中提取地址
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// 获取nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 获取gasPrice
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 解码合约字节码
	data, err := hex.DecodeString("608060405234801561000f575f5ffd5b506040516108cd3803806108cd83398181016040528101906100319190610193565b805f908161003f91906103ea565b50506104b9565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6100a58261005f565b810181811067ffffffffffffffff821117156100c4576100c361006f565b5b80604052505050565b5f6100d6610046565b90506100e2828261009c565b919050565b5f67ffffffffffffffff8211156101015761010061006f565b5b61010a8261005f565b9050602081019050919050565b8281835e5f83830152505050565b5f610137610132846100e7565b6100cd565b9050828152602081018484840111156101535761015261005b565b5b61015e848285610117565b509392505050565b5f82601f83011261017a57610179610057565b5b815161018a848260208601610125565b91505092915050565b5f602082840312156101a8576101a761004f565b5b5f82015167ffffffffffffffff8111156101c5576101c4610053565b5b6101d184828501610166565b91505092915050565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061022857607f821691505b60208210810361023b5761023a6101e4565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f6008830261029d7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82610262565b6102a78683610262565b95508019841693508086168417925050509392505050565b5f819050919050565b5f819050919050565b5f6102eb6102e66102e1846102bf565b6102c8565b6102bf565b9050919050565b5f819050919050565b610304836102d1565b610318610310826102f2565b84845461026e565b825550505050565b5f5f905090565b61032f610320565b61033a8184846102fb565b505050565b5b8181101561035d576103525f82610327565b600181019050610340565b5050565b601f8211156103a25761037381610241565b61037c84610253565b8101602085101561038b578190505b61039f61039785610253565b83018261033f565b50505b505050565b5f82821c905092915050565b5f6103c25f19846008026103a7565b1980831691505092915050565b5f6103da83836103b3565b9150826002028217905092915050565b6103f3826101da565b67ffffffffffffffff81111561040c5761040b61006f565b5b6104168254610211565b610421828285610361565b5f60209050601f831160018114610452575f8415610440578287015190505b61044a85826103cf565b8655506104b1565b601f19841661046086610241565b5f5b8281101561048757848901518255600182019150602085019450602081019050610462565b868310156104a457848901516104a0601f8916826103b3565b8355505b6001600288020188555050505b505050505050565b610407806104c65f395ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c806348f343f31461004e57806354fd4d501461007e578063aa0372e71461009c578063f56256c7146100cc575b5f5ffd5b6100686004803603810190610063919061022c565b6100e8565b6040516100759190610266565b60405180910390f35b6100866100fd565b60405161009391906102ef565b60405180910390f35b6100b660048036038101906100b1919061022c565b610188565b6040516100c39190610266565b60405180910390f35b6100e660048036038101906100e1919061030f565b6101a2565b005b6001602052805f5260405f205f915090505481565b5f80546101099061037a565b80601f01602080910402602001604051908101604052809291908181526020018280546101359061037a565b80156101805780601f1061015757610100808354040283529160200191610180565b820191905f5260205f20905b81548152906001019060200180831161016357829003601f168201915b505050505081565b5f60015f8381526020019081526020015f20549050919050565b8060015f8481526020019081526020015f20819055507fe79e73da417710ae99aa2088575580a60415d359acfad9cdd3382d59c80281d482826040516101e99291906103aa565b60405180910390a15050565b5f5ffd5b5f819050919050565b61020b816101f9565b8114610215575f5ffd5b50565b5f8135905061022681610202565b92915050565b5f60208284031215610241576102406101f5565b5b5f61024e84828501610218565b91505092915050565b610260816101f9565b82525050565b5f6020820190506102795f830184610257565b92915050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f6102c18261027f565b6102cb8185610289565b93506102db818560208601610299565b6102e4816102a7565b840191505092915050565b5f6020820190508181035f83015261030781846102b7565b905092915050565b5f5f60408385031215610325576103246101f5565b5b5f61033285828601610218565b925050602061034385828601610218565b9150509250929050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061039157607f821691505b6020821081036103a4576103a361034d565b5b50919050565b5f6040820190506103bd5f830185610257565b6103ca6020830184610257565b939250505056fea2646970667358221220826543f3c246b8f9420d59099db0adff049f1c380c8b5a1e0487a5b3154a45c864736f6c634300081e0033")
	if err != nil {
		log.Fatal(err)
	}
	// 编码构造函数 "1.0"
	version := "1.0"
	abiObj, err := abi.JSON(strings.NewReader(store.StoreABI))
	if err != nil {
		log.Fatal(err)
	}
	encodedParams, err := abiObj.Pack("", version)
	if err != nil {
		log.Fatal(err)
	}
	data = append(data, encodedParams...)

	// 创建交易
	tx := types.NewContractCreation(nonce, big.NewInt(0), 30000000, gasPrice, data)

	// 获取区块ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// 签名交易
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal(err)
	}
	// 发送交易
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易哈希:", signedTx.Hash().Hex())
	// 等待交易被挖掘
	receipt, err := waitForReceipt(client, signedTx.Hash())
	if err != nil {
		log.Fatal(err)
	}
	// 打印交易哈希
	fmt.Println(receipt.TxHash.Hex())
	// 打印合约地址
	fmt.Println(receipt.ContractAddress.Hex())
}

// 等待交易被挖掘
func waitForReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
	for {
		receipt, err := client.TransactionReceipt(context.Background(), txHash)
		if err == nil {
			return receipt, nil
		}
		if err != ethereum.NotFound {
			return nil, err
		}
		// 等待一段时间后再次查询
		time.Sleep(1 * time.Second)
	}
}

/**
 * @Description: 加载合约
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func LoadContractByAddress() *store.Store {
	client := client.GetETHClient()
	// 读取合约字节码
	contractInstance, err := store.NewStore(common.HexToAddress("0xA7FDaC712Ee946a4A55D798D9883Fc49EB9e12D7"), client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(contractInstance)
	return contractInstance
}

/**
 * @Description: 执行合约
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func ExecuteContract() {
	client := client.GetETHClient()
	// 合约实例
	contractInstance := LoadContractByAddress()
	// 私钥
	privateKey := getPrivateKey()

	// 准备数据
	var key [32]byte
	var value [32]byte
	copy(key[:], []byte("demo_save_key"))
	copy(value[:], []byte("demo_save_value11111"))

	// 获取区块ID
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 初始opt
	opt, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}

	// 执行合约方法
	tx, err := contractInstance.SetItem(opt, key, value)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易哈希：", tx.Hash().Hex())

	// 查询合约方法
	item, err := contractInstance.GetItem(nil, key)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("查询结果：", item)
	// 转换为字符串
	itemStr := string(item[:])
	fmt.Println("查询结果：", itemStr)

	// 查询结果
	callOpt := &bind.CallOpts{Context: context.Background()}

	// 执行合约方法
	item, err = contractInstance.GetItem(callOpt, key)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("查询结果：", item)
}

/**
 * @Description: ethclient + abi调用合约
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func EthclientAbiCall() {
	client := client.GetETHClient()
	// 合约地址
	contractAddr := "0xA7FDaC712Ee946a4A55D798D9883Fc49EB9e12D7"
	// 私钥
	privateKey := getPrivateKey()
	// 公钥
	publicKeyECDSA, ok := privateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error public key")
	}
	// 地址
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// Nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	contractABI, err := abi.JSON(strings.NewReader(`[{"inputs":[{"internalType":"string","name":"_version","type":"string"}],"stateMutability":"nonpayable","type":"constructor"},{"anonymous":false,"inputs":[{"indexed":false,"internalType":"bytes32","name":"key","type":"bytes32"},{"indexed":false,"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"ItemSet","type":"event"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"}],"name":"getItem","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"name":"items","outputs":[{"internalType":"bytes32","name":"","type":"bytes32"}],"stateMutability":"view","type":"function"},{"inputs":[{"internalType":"bytes32","name":"key","type":"bytes32"},{"internalType":"bytes32","name":"value","type":"bytes32"}],"name":"setItem","outputs":[],"stateMutability":"nonpayable","type":"function"},{"inputs":[],"name":"version","outputs":[{"internalType":"string","name":"","type":"string"}],"stateMutability":"view","type":"function"}]`))
	if err != nil {
		log.Fatal(err)
	}

	// 调用合约函数
	var key [32]byte
	var value [32]byte

	copy(key[:], []byte("demo_save_key_use_abi"))
	copy(value[:], []byte("demo_save_value_use_abi_11111"))
	input, err := contractABI.Pack("setItem", key, value)
	if err != nil {
		log.Fatal(err)
	}

	// 获取区块ID
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// 创建交易
	tx := types.NewTransaction(nonce, common.HexToAddress(contractAddr), big.NewInt(0), 1000000, gasPrice, input)
	// 签名交易
	singTx, err := types.SignTx(tx, types.NewEIP155Signer(chainId), privateKey)
	if err != nil {
		log.Fatal(err)
	}
	// 发送交易
	err = client.SendTransaction(context.Background(), singTx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易哈希：", singTx.Hash().Hex())

	// 查询数据
	callInput, err := contractABI.Pack("getItem", key)
	if err != nil {
		log.Fatal(err)
	}
	to := common.HexToAddress(contractAddr)
	callMsg := ethereum.CallMsg{
		To:   &to,
		Data: callInput,
	}

	// 调用合约
	result, err := client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		log.Fatal(err)
	}
	// 解析结果
	var item [32]byte
	err = contractABI.UnpackIntoInterface(&item, "getItem", result)
	if err != nil {
		log.Fatal(err)
	}
	// 转换为字符串
	itemStr := string(item[:])
	fmt.Println("查询结果：", itemStr)
}

/**
 * @Description: 执行合约 非abi方式
 * @Author: 13230
 * @Date: 2023-08-10 10:20:20
 */
func ExecuteContractUNabi() {
	client := client.GetETHClient()
	// 合约地址
	contractAddr := "0xA7FDaC712Ee946a4A55D798D9883Fc49EB9e12D7"
	// 私钥
	privateKey := getPrivateKey()
	// 公钥
	publicKeyECDSA, ok := privateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error public key")
	}
	// 地址
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// Nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	methodSignature := []byte("setItem(bytes32,bytes32)")
	methodSelector := crypto.Keccak256(methodSignature)[:4]

	var key [32]byte
	var value [32]byte
	copy(key[:], []byte("demo_save_key_no_use_abi"))
	copy(value[:], []byte("demo_save_value_no_use_abi_11111"))

	// 组合调用数据
	var input []byte
	input = append(input, methodSelector...)
	input = append(input, key[:]...)
	input = append(input, value[:]...)

	// 获取区块ID
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// 创建交易
	tx := types.NewTransaction(nonce, common.HexToAddress(contractAddr), big.NewInt(0), 1000000, gasPrice, input)
	// 签名交易
	singTx, err := types.SignTx(tx, types.NewEIP155Signer(chainId), privateKey)
	if err != nil {
		log.Fatal(err)
	}
	// 发送交易
	err = client.SendTransaction(context.Background(), singTx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("交易哈希：", singTx.Hash().Hex())

	// 查询数据
	itemsSignature := []byte("getItem(bytes32)")
	itemsSelector := crypto.Keccak256(itemsSignature)[:4]

	var callInput []byte
	callInput = append(callInput, itemsSelector...)
	callInput = append(callInput, key[:]...)

	toAddress := common.HexToAddress(contractAddr)
	callMsg := ethereum.CallMsg{
		To:   &toAddress,
		Data: callInput,
	}
	result, err := client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("查询结果1：", result)
	// 解析结果
	var item [32]byte
	copy(item[:], result)

	// 转换为字符串
	itemStr := string(item[:])
	fmt.Println("查询结果2：", itemStr)

}
