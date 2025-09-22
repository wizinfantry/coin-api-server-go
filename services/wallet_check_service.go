package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewWalletCheckService(req *models.WalletCheckRequest) (*models.WalletCheckResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_wallet_check(?, @Result)", req.UserId)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.WalletCheckResponseData{}
	if rows.Next() {
		if err := rows.Scan(&resultValue); err != nil {
			return nil, utils.ReturnErrorResult(-9998, err.Error())
		}
	}
	if !rows.NextResultSet() {
		/** 현재 스토어 프로시져에 에러 코드만 리턴 되도록 되어있음 => 향후 재설정 **/
		return nil, utils.ReturnErrorResult(resultValue, dataRecords)
	}

	for rows.Next() {
		d := &models.WalletCheckResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9996, err.Error())
		}
		dataRecords = append(dataRecords, d)
	}

	return &models.WalletCheckResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}
