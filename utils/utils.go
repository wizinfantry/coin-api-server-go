package utils

import (
	"bytes"
	"coin_api_server_go/v2/models"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
)

// 스토어드 프로시저의 여러 결과 집합을 처리하는 함수
// 첫 번째 결과 집합은 단일 정수(resultValue), 두 번째 결과 집합은 레코드 슬라이스(dataRecords)를 반환합니다.
func ProcessProcedureResults(rows *sql.Rows) (resultValue int, dataRecords []map[string]interface{}, err error) {
	// 함수 종료 시 rows 객체를 닫아 리소스를 해제합니다.
	defer func() {
		if rows != nil {
			rows.Close()
		}
	}()

	// 첫 번째 결과 집합 (Result 값) 처리
	if rows.Next() {
		var tempResult sql.NullInt64
		if err = rows.Scan(&tempResult); err != nil {
			return 0, nil, fmt.Errorf("error scanning first result set: %w", err)
		}
		if tempResult.Valid {
			resultValue = int(tempResult.Int64)
		}
	} else {
		// 첫 번째 결과 집합이 비어있는 경우
		return 0, nil, fmt.Errorf("first result set is empty")
	}

	// 다음 결과 세트로 이동 (두 번째 결과 세트)
	if !rows.NextResultSet() {
		// 두 번째 결과 세트가 없는 경우 (비어있을 수 있음)
		return resultValue, nil, nil
	}

	// 두 번째 결과 세트 처리
	cols, err := rows.Columns()
	if err != nil {
		return resultValue, nil, fmt.Errorf("error getting columns for second result set: %w", err)
	}

	for rows.Next() {
		// 동적으로 컬럼 수를 할당합니다.
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}

		// 행 스캔
		if err := rows.Scan(columnPointers...); err != nil {
			return resultValue, nil, fmt.Errorf("error scanning row in second result set: %w", err)
		}

		// 맵으로 변환
		m := make(map[string]interface{})
		for i, colName := range cols {
			val := columns[i]

			// 바이트 슬라이스를 문자열로 변환 (Go의 database/sql 드라이버는 보통 문자열 데이터를 []byte로 반환)
			if b, ok := val.([]byte); ok {
				m[colName] = string(b)
			} else {
				m[colName] = val
			}
		}
		dataRecords = append(dataRecords, m)
	}

	return resultValue, dataRecords, nil
}

func RequestBodyLog(c *gin.Context) (io.ReadCloser, error) {
	if gin.Mode() != gin.DebugMode {
		return c.Request.Body, nil
	}

	requestBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		return c.Request.Body, err
	}

	// JSON 포맷팅 출력
	var bodyJSON interface{}
	if err := json.Unmarshal(requestBody, &bodyJSON); err != nil {
		fmt.Println("Failed to parse JSON:", err)
	} else {
		formattedJSON, _ := json.MarshalIndent(bodyJSON, "", "  ")
		fmt.Printf("Request Body:\n%s\n", formattedJSON)
	}

	// c.Request.Body 재설정
	c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))

	return c.Request.Body, nil
}

func ReturnErrorResult(result int, data interface{}) *models.ErrorResult {
	return &models.ErrorResult{
		Result: result,
		Data:   data,
	}
}
