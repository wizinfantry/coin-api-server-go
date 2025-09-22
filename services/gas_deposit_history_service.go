package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewGasDepositHistoryService(req *models.GasDepositHistoryRequest) (*models.GasDepositHistoryResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_get_gas_deposit_history(?, @Result)", req.UserId)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.GasDepositHistoryResponseData{}
	if rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, utils.ReturnErrorResult(-9999, err.Error())
		}
		if len(cols) == 3 {
			d := &models.ErrorDetails{}
			if err := rows.StructScan(d); err != nil {
				return nil, utils.ReturnErrorResult(-9998, err.Error())
			} else {
				return nil, utils.ReturnErrorResult(-9997, d)
			}
		}
		if err := rows.Scan(&resultValue); err != nil {
			return nil, utils.ReturnErrorResult(-9996, err.Error())
		}
	}

	if !rows.NextResultSet() {
		return nil, utils.ReturnErrorResult(-9995, dataRecords)
	}

	for rows.Next() {
		d := &models.GasDepositHistoryResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9994, err.Error())
		}
		dataRecords = append(dataRecords, d)
	}

	return &models.GasDepositHistoryResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}
