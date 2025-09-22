package services

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/models"
	"coin_api_server_go/v2/utils"
)

func NewJettonCoinBalanceService(req *models.JettonCoinBalanceRequest) (*models.JettonCoinBalanceResponse, *models.ErrorResult) {
	// 1. 프로시저 실행 및 결과 행(rows) 가져오기
	rows, err := db.DB.Queryx("CALL sp_get_jetton_coin_balance(?, @Result)", req.UserID)
	if err != nil {
		return nil, utils.ReturnErrorResult(-9999, err.Error())
	}
	defer rows.Close()

	resultValue := -9999
	dataRecords := []*models.JettonCoinBalanceResponseData{}

	// 2. 결과 세트 처리 시작
	// MySQL 드라이버의 특성상, 프로시저가 반환하는 첫 번째 결과 세트를 처리해야 합니다.
	// 만약 프로시저가 SELECT @Result; SELECT ...; 순서로 반환하면, 첫 번째 결과는 단일 열입니다.
	// 현재 오류로 미루어 볼 때, 첫 번째 결과 세트는 단일 열입니다.
	// 따라서 'rows.Scan'은 하나의 변수만 인자로 받아야 합니다.
	if rows.Next() {
		/**
		**/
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

	// 3. NextResultSet()을 호출하여 두 번째 결과 세트로 이동합니다.
	// 이 메서드를 통해 프로시저가 반환하는 다른 SELECT 결과 세트로 이동할 수 있습니다.
	if !rows.NextResultSet() {
		// 더 이상 결과 세트가 없으면 바로 반환
		return nil, utils.ReturnErrorResult(-9994, dataRecords)
	}

	// 4. 두 번째 결과 세트 (실제 데이터)를 순회하며 스캔
	for rows.Next() {
		d := &models.JettonCoinBalanceResponseData{}
		// 이제 'd'의 필드 수와 일치하는 열이 반환될 것을 기대합니다.
		// if err := rows.Scan(&d.UserID, &d.Balance, &d.UpdatedAt); err != nil {
		if err := rows.StructScan(d); err != nil {
			return nil, utils.ReturnErrorResult(-9993, err.Error())
		}
		// dataRecords = append(dataRecords, d)
		dataRecords = append(dataRecords, d)
	}

	// 5. 모든 결과 세트 처리가 완료되었으므로 최종 응답 반환
	return &models.JettonCoinBalanceResponse{
		Result: resultValue,
		Data:   dataRecords,
	}, nil
}

// func NewJettonCoinBalanceService(req *models.JettonCoinBalanceRequest) *models.DataResult {
// 	rows, err := db.DB.Query("CALL sp_get_jetton_coin_balance(?, @Result)", req.UserID)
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
