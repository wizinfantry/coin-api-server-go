package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewChipsConvertHistoryService(req *models.ChipsConvertHistoryRequest) (*models.ChipsConvertHistoryResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_get_chip_to_jetton_convert_history(?, @Result)", req.UserId)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.ChipsConvertHistoryResponseData{}
	if rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, utils.ReturnErrorResult(-9998, err.Error())
		}
		if len(cols) == 3 {
			d := &models.ErrorDetails{}
			if err := rows.StructScan(d); err != nil {
				return nil, utils.ReturnErrorResult(-9997, err.Error())
			}
			return nil, utils.ReturnErrorResult(-9996, d)
		}
		if err := rows.Scan(&resultValue); err != nil {
			return nil, utils.ReturnErrorResult(-9995, err.Error())
		}
	}

	if !rows.NextResultSet() {
		return nil, utils.ReturnErrorResult(resultValue, nil)
	}

	for rows.Next() {
		d := &models.ChipsConvertHistoryResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9994, err.Error())
		}
		dataRecords = append(dataRecords, d)
	}

	return &models.ChipsConvertHistoryResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}
