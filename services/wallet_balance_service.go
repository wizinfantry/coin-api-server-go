package services

import (
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
	"context"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func NewWalletBalanceService(req *models.WalletBalanceRequest) (*models.WalletBalanceResponse, *models.ErrorResult) {

	// 1, providerUrl 설정
	providerUrl := "https://bsc-testnet.drpc.org"

	// 2. 이더리움 네트워크 연결 (provider 역활)
	client, err := ethclient.Dial(providerUrl)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}

	// 3. 잔액을 조회할 공개키(주소)
	account := common.HexToAddress(req.PublicKey)

	// 4. 잔액 조회
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9998, err.Error())
	}

	// // 잔액은 가장 작은 단위인 'wei'로 반환됩니다.
	// // 1 ETH = 10^18 wei
	// fmt.Println("Balance (in wei):", balance)

	// // 'wei' 단위를 'ETH' 단위로 변환
	// fBalance := new(big.Float)
	// fBalance.SetString(balance.String())
	// ethValue := new(big.Float).Quo(fBalance, big.NewFloat(1e18))
	// balanceString := ethValue.String()

	// 5. 변환 함수 사용
	balanceString, err := utils.ToDecimalString(balance, 18)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9997, err.Error())
	}

	return &models.WalletBalanceResponse{
		Result: 0,
		Data: &models.WalletBalanceResponseData{
			PublicKey: &req.PublicKey,
			Balance:   &balanceString,
		},
	}, nil
}
