package db

// import (
// 	"database/sql"
// 	"fmt"

// 	_ "github.com/go-sql-driver/mysql" // MySQL 드라이버 임포트
// )

// var DB *sql.DB // 전역 또는 의존성 주입을 통해 사용

// func InitDB() error {
// 	// 실제 DB 연결 정보로 대체해야 합니다.
// 	// 예: "user:password@tcp(127.0.0.1:3306)/database_name?parseTime=true"
// 	dataSourceName := "root:??????????@tcp(192.168.0.22:3306)/bnb_naegiplay_database?parseTime=true"
// 	var err error
// 	DB, err = sql.Open("mysql", dataSourceName)
// 	if err != nil {
// 		return fmt.Errorf("failed to open database: %w", err)
// 	}

// 	// 연결 테스트
// 	if err = DB.Ping(); err != nil {
// 		return fmt.Errorf("failed to connect to database: %w", err)
// 	}

// 	// 연결 풀 설정 (선택 사항, 필요에 따라 조정)
// 	DB.SetMaxOpenConns(10) // 최대 오픈 연결 수
// 	DB.SetMaxIdleConns(5)  // 최대 유휴 연결 수

// 	fmt.Println("Database connected successfully!")
// 	return nil
// }
