package services

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
	"context"
	"crypto/ecdsa"
	"math/big"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func NewWalletJettonSendService(req *models.WalletJettonSendRequest) (*models.WalletJettonSendResponse, *models.ErrorResult) {
	// 1. providerUrl 설정
	providerUrl := "https://bsc-testnet.drpc.org"
	client, err := ethclient.Dial(providerUrl)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}

	// 2. 프라이빗 키 로드
	privateKey, err := crypto.HexToECDSA(req.FromPrivateKey)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9998, err.Error())
	}

	// 3. 보내는 사람 주소와 논스 조회
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, utils.ReturnErrorResult(-9997, "error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9996, err.Error())
	}

	// 4. 컨트랙트 주소, 수신자 주소, 보낼 금액 설정
	jettonAddress := common.HexToAddress(req.JettonAddress)
	toAddress := common.HexToAddress(req.ToPublicKey)

	// 5. decimals 조회
	contract := utils.NewERC20Caller(jettonAddress, client)
	decimals, err := contract.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, utils.ReturnErrorResult(-9995, err.Error())
	}

	// 6. amount를 wei(가장 작은 단위)로 변환 (ethers.parseUnits 역할)
	amountInBigInt, ok := new(big.Int).SetString(strconv.FormatFloat(req.Amount, 'f', -1, 64), 10)
	if !ok {
		return nil, utils.ReturnErrorResult(-9994, "invalid amount string")
	}

	amountInWei := utils.ToTokenWei(amountInBigInt, decimals)
	if amountInWei == nil {
		return nil, utils.ReturnErrorResult(-9993, "error converting amount to wei")
	}

	// 7. 트랜잭션 데이터 생성 (contract.transfer 역할)
	// 이 부분은 utils.NewERC20Caller의 abi를 직접 사용해야 합니다.
	parsedABI, err := abi.JSON(strings.NewReader(`[{"constant":false,"inputs":[{"name":"_to","type":"address"},{"name":"_value","type":"uint256"}],"name":"transfer","outputs":[{"name":"","type":"bool"}],"payable":false,"stateMutability":"nonpayable","type":"function"}]`))
	if err != nil {
		return nil, utils.ReturnErrorResult(-9992, err.Error())
	}

	// 트랜잭션 호출 데이터를 인코딩
	data, err := parsedABI.Pack("transfer", toAddress, amountInWei)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9991, err.Error())
	}

	// 8. 가스 가격 및 한도 설정
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, utils.ReturnErrorResult(-9990, err.Error())
	}
	// 토큰 전송은 일반 ETH 전송보다 가스 한도가 높음
	gasLimit := uint64(100000)

	// 9. 트랜잭션 생성 및 서명
	// toAddress 대신 컨트랙트 주소를 사용합니다.
	// value는 0으로 설정 (토큰 전송에는 ETH가 필요하지 않음)
	tx := types.NewTransaction(nonce, jettonAddress, big.NewInt(0), gasLimit, gasPrice, data)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, utils.ReturnErrorResult(-9989, err.Error())
	}
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9988, err.Error())
	}

	// 10. 서명된 트랜잭션 전송
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9987, err.Error())
	}

	// 11. 트랜잭션 해시 반환
	transactionHash := signedTx.Hash().Hex()
	return &models.WalletJettonSendResponse{
		Result: 0,
		Data: &models.WalletJettonSendResponseData{
			TransactionHash: &transactionHash,
		},
	}, nil
}
