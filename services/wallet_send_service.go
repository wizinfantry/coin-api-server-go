package services

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
	"context"
	"crypto/ecdsa"
	"math/big"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func NewWalletSendService(req *models.WalletSendRequest) (*models.WalletSendResponse, *models.ErrorResult) {
	// 1. providerUrl 설정
	providerUrl := "https://bsc-testnet.drpc.org"
	client, err := ethclient.Dial(providerUrl)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}

	// 2. 프라이빗 키 로드 (ethers.Wallet(fromPrivateKey, provider) 역할)
	// 주의: 이 예제는 테스트를 위한 것이며, 실제로는 프라이빗 키를 코드에 직접 노출하면 안 됩니다.
	privateKey, err := crypto.HexToECDSA(req.FromPrivateKey)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9998, err.Error())
	}

	// 3. 보내는 사람의 주소 추출 및 논스 조회
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		// log.Fatal("error casting public key to ECDSA")
		return nil, utils.ReturnErrorResult(-9997, "error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		// log.Fatalf("Failed to get pending nonce: %v", err)
		return nil, utils.ReturnErrorResult(-9996, err.Error())
	}

	// 4. 가스 가격 및 한도 설정
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		// log.Fatalf("Failed to get suggested gas price: %v", err)
		return nil, utils.ReturnErrorResult(-9995, err.Error())
	}
	gasLimit := uint64(21000) // 일반적인 이더리움 전송의 가스 한도

	// 5. 보낼 이더 양 설정 (wei 단위로 변환)
	// ethers.parseEther(amountInEther) 역할
	amountInEther := strconv.FormatFloat(req.Amount, 'f', -1, 64)
	value, ok := new(big.Int).SetString(amountInEther, 10)
	if !ok {
		// log.Fatal("Invalid amount")
		return nil, utils.ReturnErrorResult(-9994, "Invalid amount")
	}
	value = value.Mul(value, big.NewInt(1e18))

	// 6. 받는 사람 주소 설정
	toAddress := common.HexToAddress(req.ToPublicKey)

	// 7. 트랜잭션 생성
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	// 8. 트랜잭션 서명 (wallet.sendTransaction 역할)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		// log.Fatalf("Failed to get chain ID: %v", err)
		return nil, utils.ReturnErrorResult(-9993, err.Error())
	}
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		// log.Fatalf("Failed to sign transaction: %v", err)
		return nil, utils.ReturnErrorResult(-9992, err.Error())
	}

	// 9. 서명된 트랜잭션 전송
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		// log.Fatalf("Failed to send transaction: %v", err)
		return nil, utils.ReturnErrorResult(-9991, err.Error())
	}
	// fmt.Printf("Transaction sent! Hash: %s\n", signedTx.Hash().Hex())
	transactionHash := signedTx.Hash().Hex()

	return &models.WalletSendResponse{
		Result: 0,
		Data: &models.WalletSendResponseData{
			TransactionHash: &transactionHash,
		},
	}, nil
}
