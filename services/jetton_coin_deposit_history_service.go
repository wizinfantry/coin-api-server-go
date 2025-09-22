package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewJettonCoinDepositHistoryService(req *models.JettonCoinDepositHistoryRequest) (*models.JettonCoinDepositHistoryResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_get_deposit_history(?, @Result)", req.UserID)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.JettonCoinDepositHistoryResponseData{}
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
	if !rows.NextResultSet() {
		return nil, utils.ReturnErrorResult(-9994, dataRecords)
	}
	for rows.Next() {
		d := &models.JettonCoinDepositHistoryResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9993, err.Error())
		}
		// if err := rows.Scan(
		// 	&d.TransactionId,
		// 	&d.SenderUserId,
		// 	&d.ReceiverUserId,
		// 	&d.Amount,
		// 	&d.Type,
		// 	&d.WalletAddress,
		// 	&d.TransactionHash,
		// 	&d.BeforeBalance,
		// 	&d.AfterBalance,
		// 	&d.CreateAt,
		// ); err != nil {
		// 	return nil, &models.ErrorResult{
		// 		Result: -9996,
		// 		Data:   err.Error(),
		// 	}
		// }
		dataRecords = append(dataRecords, d)
	}
	return &models.JettonCoinDepositHistoryResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}

// func NewJettonCoinDepositHistoryService(req *models.JettonCoinDepositHistoryRequest) *models.DataResult {
// 	rows, err := db.DB.Query("CALL sp_get_deposit_history(?, @Result)", req.UserID)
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
