package main

import (
	"coin_api_server_go/v2/db"
	"coin_api_server_go/v2/handlers"
	"fmt"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 데이터베이스 초기화
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.DB.Close() // 애플리케이션 종료 시 DB 연결 닫기

	router := gin.Default()
	router.Use(cors.Default())

	// 환경 변수에서 포트 읽기, 없으면 기본값 11809 사용
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "11809"
	}

	router.POST("/users/sync", handlers.NewUsersSyncHandler)
	router.POST("/jetton-coin/balance", handlers.NewJettonCoinBalanceHandler)
	router.POST("/jetton-coin/deposit", handlers.NewJettonCoinDepositHandler)
	router.POST("/jetton-coin/withdraw", handlers.NewJettonCoinWithdrawHandler)
	router.POST("/jetton-coin/deposit-history", handlers.NewJettonCoinDepositHistroyHandler)
	router.POST("/jetton-coin/withdraw-history", handlers.NewJettonCoinWithdrawHistroyHandler)
	router.POST("/jetton-coin/withdraw-request", handlers.NewJettonCoinWithdrawRequestHandler)
	router.POST("/jetton-coin/handle-withdraw-request", handlers.NewJettonCoinHandleWithdrawRequestHandler)
	router.POST("/wallet/register", handlers.NewWalletRegisterHandler)
	router.POST("/wallet/update", handlers.NewWalletUpdateHandler)
	router.POST("/wallet/check", handlers.NewWalletCheckHandler)
	// router.POST("/wallet/get-jetton-deposit-wallet", 사용하지 않음)
	router.POST("/wallet/info", handlers.NewWalletInfoHandler)
	router.POST("/wallet/balance", handlers.NewWalletBalanceHandler)
	router.POST("/wallet/jetton-balance", handlers.NewWalletJettonBalanceHandler)
	router.POST("/wallet/send", handlers.NewWalletSendHandler)
	router.POST("/wallet/jetton-send", handlers.NewWalletJettonSendHandler)
	router.POST("/gas/balance", handlers.NewGasBalanceHandler)
	router.POST("/gas/fees", handlers.NewGasFeesHandler)
	router.POST("/gas/deposit", handlers.NewGasDepositHandler)
	router.POST("/gas/deposit-history", handlers.NewGasDepositHistoryHandler)
	router.POST("/chips/purchase-with-jetton-coin", handlers.NewChipsPurchaseWithJettonCoinHandler)
	router.POST("/chips/convert-to-jetton-coin", handlers.NewChipsConvertChipsToJettonCoinHandler)
	router.POST("/chips/convert-history", handlers.NewChipsConvertHistoryHandler)
	router.POST("/jetton-product/select", handlers.NewJettonProductSelectHandler)
	router.POST("/chip-product/select", handlers.NewChipProductSelectHandler)

	log.Printf("API 서버가 %s 포트에서 실행 중입니다.", port)
	router.Run(fmt.Sprintf(":%s", port))
}
