package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewJettonProductSelectService(req *models.JettonProductSelectRequest) (*models.JettonProductSelectResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_jetton_product_select(@Result)")
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.JettonProductSelectResponseData{}
	if rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, utils.ReturnErrorResult(-9998, err.Error())
		}
		if len(cols) == 3 {
			d := &models.ErrorDetails{}
			if err := rows.StructScan(d); err != nil {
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
		d := &models.JettonProductSelectResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9994, err.Error())
		}
		dataRecords = append(dataRecords, d)
	}

	return &models.JettonProductSelectResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}
