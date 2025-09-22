package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewChipsConvertChipsToJettonCoinService(req *models.ChipsConvertChipsToJettonCoinRequest) (*models.ChipsConvertChipsToJettonCoinResponse, *models.ErrorResult) {
	rows, err := db.DB.Queryx("CALL sp_convert_chips_to_jetton_coin(?,?,?, @Result)", req.UserId, req.BeforeBalance, req.PurchaseProductId)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.ChipsConvertChipsToJettonCoinResponseData{}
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
		return nil, utils.ReturnErrorResult(-9994, nil)
	}

	for rows.Next() {
		d := &models.ChipsConvertChipsToJettonCoinResponseData{}
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9993, err.Error())
		}
		dataRecords = append(dataRecords, d)
	}

	return &models.ChipsConvertChipsToJettonCoinResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}
