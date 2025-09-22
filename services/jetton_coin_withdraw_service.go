package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewJettonCoinWithdrawService(req *models.JettonCoinWithdrawRequest) (*models.JettonCoinWithdrawResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_withdraw_jetton_coin(?, ?, ?, ?, @Result)", req.WalletAddress, req.Amount, req.TransactionHash, req.WithdrawTime)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.JettonCoinWithdrawResponseData{}

	if rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, utils.ReturnErrorResult(-9998, err.Error())
		}
		if len(cols) == 3 {
			d := &models.ErrorDetails{}
			if err := rows.StructScan(d); err != nil {
				return nil, utils.ReturnErrorResult(-9997, err.Error())
			} else {
				return nil, utils.ReturnErrorResult(-9996, d)
			}
		}
		if err := rows.Scan(&resultValue); err != nil {
			return nil, utils.ReturnErrorResult(-9995, err.Error())
		}
	}

	return &models.JettonCoinWithdrawResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil

}

// func NewJettonCoinWithdrawService(req *models.JettonCoinWithdrawRequest) *models.DataResult {
// 	rows, err := db.DB.Query("CALL sp_withdraw_jetton_coin(?, ?, ?, ?, @Result)", req.WalletAddress, req.Amount, req.TransactionHash, req.WithdrawTime)
// 	if err != nil {
// 		return &models.DataResult{
// 			Result: -9999,
// 			Data:   err.Error(),
// 		}
// 	}
// 	defer rows.Close()

// 	resultValue, dataRecords, err := utils.ProcessProcedureResults(rows)
// 	if err != nil {
// 		return &models.DataResult{
// 			Result: -9999,
// 			Data:   err.Error(),
// 		}
// 	}

// 	return &models.DataResult{
// 		Result: resultValue,
// 		Data:   dataRecords,
// 	}
// }
