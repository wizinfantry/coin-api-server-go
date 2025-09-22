package services

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func NewWalletJettonBalanceService(req *models.WalletJettonBalanceRequest) (*models.WalletJettonBalanceResponse, *models.ErrorResult) {
	// 1. providerUrl 설정
	providerUrl := "https://bsc-testnet.drpc.org"
	client, err := ethclient.Dial(providerUrl)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}

	// 2. 컨트랙트 주소 설정 (예시 주소)
	jettonAddress := common.HexToAddress(req.JettonAddress) // 실제 ERC-20 컨트랙트 주소로 변경해야 합니다.
	publicKey := common.HexToAddress(req.PublicKey)         // 잔액을 조회할 지갑 주소로 변경해야 합니다.

	// 3. 컨트랙트 객체 생성
	contract := utils.NewERC20Caller(jettonAddress, client)

	// 4. balanceOf 함수 호출
	balance, err := contract.BalanceOf(&bind.CallOpts{}, publicKey)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9998, err.Error())
	}

	// 5. decimals 함수 호출
	decimals, err := contract.Decimals(&bind.CallOpts{})
	if err != nil {
		return nil, utils.ReturnErrorResult(-9997, err.Error())
	}

	balanceString, err := utils.ToDecimalString(balance, uint8(decimals))
	if err != nil {
		return nil, utils.ReturnErrorResult(-9996, err.Error())
	}

	return &models.WalletJettonBalanceResponse{
		Result: 0,
		Data: &models.WalletJettonBalanceResponseData{
			PublicKey:     &req.PublicKey,
			JettonAddress: &req.JettonAddress,
			Balance:       &balanceString,
		},
	}, nil
}
