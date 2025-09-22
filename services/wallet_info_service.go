package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
	"encoding/hex"

	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func NewWalletInfoService(req *models.WalletInfoRequest) (*models.WalletInfoResponse, *models.WalletCreateResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_wallet_info(?, @Result)", req.UserId)
	if err != nil {
		return nil, nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.WalletInfoResponseData{}
	if rows.Next() {
		if err := rows.Scan(&resultValue); err != nil {
			return nil, nil, utils.ReturnErrorResult(-9998, err.Error())
		}
	}
	if resultValue == 1 {
		// 지갑 생성 되어 있지 않음 => 지갑 생성 => 지갑 저장
		// 1. providerUrl 설정
		providerUrl := "https://bsc-testnet.drpc.org"
		// 2. 이더리움 클라이언트 연결 (provider 역할)
		_, err := ethclient.Dial(providerUrl)
		if err != nil {
			fmt.Printf("Failed to connect to the Ethereum network: %v\n", err)
			return nil, nil, utils.ReturnErrorResult(-9997, err.Error())
		}
		// 3. 임의의 키(Private Key) 생성 (wallet.createRandom() 역할)
		privateKey, err := crypto.GenerateKey()
		if err != nil {
			fmt.Printf("Failed to generate private key: %v\n", err)
			return nil, nil, utils.ReturnErrorResult(-9996, err.Error())
		}
		// 4. 개인키(Private Key) 추출
		privateKeyHex := crypto.FromECDSA(privateKey)
		fmt.Printf("Private Key: %x\n", privateKeyHex)
		// 5. 공개키(Public Key) 추출
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			fmt.Printf("Failed to cast public key to ECDSA\n")
			return nil, nil, utils.ReturnErrorResult(-9995, "Failed to cast public key to ECDSA")
		}
		// 6. 지갑 주소(Public Address) 추출 (wallet.address 역할)
		address := crypto.PubkeyToAddress(*publicKeyECDSA)
		fmt.Printf("Public Address: %s\n", address.Hex())

		walletRows, walletErr := db.DB.Queryx("CALL sp_wallet_create(?, ?, ?, @Result)", address.Hex(), "0x"+hex.EncodeToString(privateKeyHex), req.UserId)
		if walletErr != nil {
			return nil, nil, utils.ReturnErrorResult(-9994, walletErr.Error())
		}
		defer walletRows.Close()

		walletResultValue := -9999
		walletDataRecords := []*models.WalletCreateResponseData{}
		if walletRows.Next() {
			if err := walletRows.Scan(&walletResultValue); err != nil {
				return nil, nil, utils.ReturnErrorResult(-9993, err.Error())
			}
		}
		if !walletRows.NextResultSet() {
			return nil, nil, utils.ReturnErrorResult(walletResultValue, walletDataRecords)
		}
		for walletRows.Next() {
			d := &models.WalletCreateResponseData{}
			if err := walletRows.StructScan(d); err != nil {
				return nil, nil, utils.ReturnErrorResult(-9992, err.Error())
			}
			walletDataRecords = append(walletDataRecords, d)
		}
		return nil, &models.WalletCreateResponse{
			Result: walletResultValue,
			Data:   walletDataRecords,
		}, nil
	}

	if !rows.NextResultSet() {
		return nil, nil, utils.ReturnErrorResult(resultValue, dataRecords)
	}

	for rows.Next() {
		d := &models.WalletInfoResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, nil, utils.ReturnErrorResult(-9991, err.Error())
		}
		dataRecords = append(dataRecords, d)
	}

	return &models.WalletInfoResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil, nil
}
