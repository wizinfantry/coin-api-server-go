package models

type DataResult struct {
	Result int         `json:"Result"`
	Data   interface{} `json:"Data"`
}

type ErrorResult struct {
	Result int         `json:"Result"`
	Data   interface{} `json:"Data"`
}

type ErrorDetails struct {
	Result       *int    `db:"Result" json:"Result"`
	ErrorCode    *int    `db:"ErrorCode" json:"ErrorCode"`
	ErrorMessage *string `db:"ErrorMessage" json:"ErrorMessage"`
}

// ==============================================================================
type UsersSyncRequest struct {
	UserID string `json:"userId"`
}
type UsersSyncResponse struct {
	Result int                      `json:"Result"`
	Data   []*UsersSyncResponseData `json:"Data"`
}
type UsersSyncResponseData struct{}

// ==============================================================================
type JettonCoinBalanceRequest struct {
	UserID string `json:"userId"`
}
type JettonCoinBalanceResponse struct {
	Result int                              `json:"Result"`
	Data   []*JettonCoinBalanceResponseData `json:"Data"`
}
type JettonCoinBalanceResponseData struct {
	// Balance   *float64   `db:"balance" json:"balance"`
	UserID    *string `db:"user_id" json:"user_id"`
	Balance   *string `db:"balance" json:"balance"`
	UpdatedAt *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
type JettonCoinDepositRequst struct {
	WalletAddress   string  `json:"walletAddress"`
	Amount          float64 `json:"amount"`
	TransactionHash string  `json:"transactionHash"`
	DepositTime     int32   `json:"depositTime"`
}
type JettonCoinDepositResponse struct {
	Result int                              `json:"Result"`
	Data   []*JettonCoinDepositResponseData `json:"Data"`
}
type JettonCoinDepositResponseData struct {
	// Balance   *float64   `db:"balance" json:"balance"`
	UserID    *string `db:"user_id" json:"user_id"`
	Balance   *string `db:"balance" json:"balance"`
	UpdatedAt *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
type JettonCoinWithdrawRequest struct {
	WalletAddress   string  `json:"walletAddress"`
	Amount          float64 `json:"amount"`
	TransactionHash string  `json:"transactionHash"`
	WithdrawTime    int32   `json:"withdrawTime"`
}
type JettonCoinWithdrawResponse struct {
	Result int                               `json:"Result"`
	Data   []*JettonCoinWithdrawResponseData `json:"Data"`
}
type JettonCoinWithdrawResponseData struct{}

// ==============================================================================
type JettonCoinDepositHistoryRequest struct {
	UserID string `json:"userId"`
}
type JettonCoinDepositHistoryResponse struct {
	Result int                                     `json:"Result"`
	Data   []*JettonCoinDepositHistoryResponseData `json:"Data"`
}
type JettonCoinDepositHistoryResponseData struct {
	// Amount          *float64   `db:"amount" json:"amount"`
	// BeforeBalance   *float64   `db:"before_balance" json:"before_balance"`
	// AfterBalance    *float64   `db:"after_balance" json:"after_balance"`
	TransactionId   *int    `db:"transaction_id" json:"transaction_id"`
	SenderUserId    *string `db:"sender_user_id" json:"sender_user_id"`
	ReceiverUserId  *string `db:"receiver_user_id" json:"receiver_user_id"`
	Amount          *string `db:"amount" json:"amount"`
	Type            *string `db:"type" json:"type"`
	WalletAddress   *string `db:"wallet_address" json:"wallet_address"`
	TransactionHash *string `db:"transaction_hash" json:"transaction_hash"`
	BeforeBalance   *string `db:"before_balance" json:"before_balance"`
	AfterBalance    *string `db:"after_balance" json:"after_balance"`
	CreateAt        *string `db:"created_at" json:"created_at"`
}

/*
CREATE TABLE `jetton_coin_transactions` (
  `transaction_id` int NOT NULL AUTO_INCREMENT,
  `sender_user_id` varchar(255) DEFAULT NULL,
  `receiver_user_id` varchar(255) DEFAULT NULL,
  `amount` decimal(30,18) NOT NULL,
  `type` varchar(50) NOT NULL,
  `wallet_address` varchar(255) DEFAULT NULL,
  `transaction_hash` varchar(255) DEFAULT NULL,
  `before_balance` decimal(30,18) DEFAULT NULL,
  `after_balance` decimal(30,18) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`transaction_id`),
  UNIQUE KEY `transaction_hash` (`transaction_hash`),
  KEY `idx_wallet_address` (`wallet_address`)
) ENGINE=InnoDB AUTO_INCREMENT=19 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
*/

// ==============================================================================
type JettonCoinWithdrawHistoryRequest struct {
	UserID string `json:"userId"`
}
type JettonCoinWithdrawHistoryResponse struct {
	Result int                                      `json:"Result"`
	Data   []*JettonCoinWithdrawHistoryResponseData `json:"Data"`
}
type JettonCoinWithdrawHistoryResponseData struct {
	// Amount          *float64   `db:"amount" json:"amount"`
	// BeforeBalance   *float64   `db:"before_balance" json:"before_balance"`
	// AfterBalance    *float64   `db:"after_balance" json:"after_balance"`
	TransactionId   *int    `db:"transaction_id" json:"transaction_id"`
	SenderUserId    *string `db:"sender_user_id" json:"sender_user_id"`
	ReceiverUserId  *string `db:"receiver_user_id" json:"receiver_user_id"`
	Amount          *string `db:"amount" json:"amount"`
	Type            *string `db:"type" json:"type"`
	WalletAddress   *string `db:"wallet_address" json:"wallet_address"`
	TransactionHash *string `db:"transaction_hash" json:"transaction_hash"`
	BeforeBalance   *string `db:"before_balance" json:"before_balance"`
	AfterBalance    *string `db:"after_balance" json:"after_balance"`
	CreateAt        *string `db:"created_at" json:"created_at"`
}

// ==============================================================================
type JettonCoinWithdrawRequestRequest struct {
	UserId        string  `json:"userId"`
	WalletAddress string  `json:"walletAddress"`
	Amount        float64 `json:"amount"`
}
type JettonCoinWithdrawRequestResponse struct {
	Result int                                      `json:"Result"`
	Data   []*JettonCoinWithdrawRequestResponseData `json:"Data"`
}
type JettonCoinWithdrawRequestResponseData struct{}

// ==============================================================================
type JettonCoinHandleWithdrawRequst struct{}
type JettonCoinHandleWithdrawRequstResponse struct {
	Result int                                           `json:"Result"`
	Data   []*JettonCoinHandleWithdrawRequesResponseData `json:"Data"`
}
type JettonCoinHandleWithdrawRequesResponseData struct {
	// transaction_id, sender_user_id, receiver_user_id, amount, type, wallet_address, transaction_hash, before_balance, after_balance, created_at
	// Amount          *float64   `db:"amount" json:"amount"`
	// BeforeBalance   *float64   `db:"before_balance" json:"before_balance"`
	// AfterBalance    *float64   `db:"after_balance" json:"after_balance"`
	TransactionId   *int    `db:"transaction_id" json:"transaction_id"`
	SenderUserId    *string `db:"sender_user_id" json:"sender_user_id"`
	ReceiverUserId  *string `db:"receiver_user_id" json:"receiver_user_id"`
	Amount          *string `db:"amount" json:"amount"`
	Type            *string `db:"type" json:"type"`
	WalletAddress   *string `db:"wallet_address" json:"wallet_address"`
	TransactionHash *string `db:"transaction_hash" json:"transaction_hash"`
	BeforeBalance   *string `db:"before_balance" json:"before_balance"`
	AfterBalance    *string `db:"after_balance" json:"after_balance"`
	CreateAt        *string `db:"created_at" json:"created_at"`
}

// ==============================================================================
type WalletRegisterRequest struct {
	WalletAddress string `json:"walletAddress"`
	UserId        string `json:"userId"`
}
type WalletRegisterResponse struct {
	Result int                           `json:"Result"`
	Data   []*WalletRegisterResponseData `json:"Data"`
}

type WalletRegisterResponseData struct{}

// ==============================================================================
type WalletUpdateRequest struct {
	WalletAddress string `json:"walletAddress"`
	UserId        string `json:"userId"`
}
type WalletUpdateResponse struct {
	Result int                         `json:"Result"`
	Data   []*WalletUpdateResponseData `json:"Data"`
}
type WalletUpdateResponseData struct{}

// ==============================================================================
/**
CREATE TABLE `wallets` (
  `user_id` varchar(255) NOT NULL,
  `wallet_address` varchar(255) NOT NULL,
  `private_key` varchar(255) NOT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
**/
type WalletCheckRequest struct {
	UserId string `json:"userId"`
}
type WalletCheckResponse struct {
	Result int                        `json:"Result"`
	Data   []*WalletCheckResponseData `json:"Data"`
}
type WalletCheckResponseData struct {
	UserId        *string `db:"user_id" json:"user_id"`
	WalletAddress *string `db:"wallet_address" json:"wallet_address"`
	PrivateKey    *string `db:"private_key" json:"private_key"`
	CreatedAt     *string `db:"created_at" json:"created_at"`
	UpdatedAt     *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
/** 사용하지 않음 **/
type WalletGetJettonDepositWalletRequest struct{}
type WalletGetJettonDepositWalletResponse struct {
	Result int                                         `json:"Result"`
	Data   []*WalletGetJettonDepositWalletResponseData `json:"Data"`
}
type WalletGetJettonDepositWalletResponseData struct{}

// ==============================================================================
type WalletInfoRequest struct {
	UserId string `json:"userId"`
}
type WalletInfoResponse struct {
	Result int                       `json:"Result"`
	Data   []*WalletInfoResponseData `json:"Data"`
}
type WalletInfoResponseData struct {
	UserId        *string `db:"user_id" json:"user_id"`
	WalletAddress *string `db:"wallet_address" json:"wallet_address"`
	PrivateKey    *string `db:"private_key" json:"private_key"`
	CreatedAt     *string `db:"created_at" json:"created_at"`
	UpdatedAt     *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
/**
CREATE TABLE `wallets` (
  `user_id` varchar(255) NOT NULL,
  `wallet_address` varchar(255) NOT NULL,
  `private_key` varchar(255) NOT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
**/
type WalletCreateResponse struct {
	Result int                         `json:"Result"`
	Data   []*WalletCreateResponseData `json:"Data"`
}
type WalletCreateResponseData struct {
	UserId        *string `db:"user_id" json:"user_id"`
	WalletAddress *string `db:"wallet_address" json:"wallet_address"`
	PrivateKey    *string `db:"private_key" json:"private_key"`
	CreatedAt     *string `db:"created_at" json:"created_at"`
	UpdatedAt     *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
type WalletBalanceRequest struct {
	PublicKey string `json:"publicKey"`
}
type WalletBalanceResponse struct {
	Result int                        `json:"Result"`
	Data   *WalletBalanceResponseData `json:"Data"`
}
type WalletBalanceResponseData struct {
	PublicKey *string `json:"publicKey"`
	Balance   *string `json:"balance"`
}

// ==============================================================================
type WalletJettonBalanceRequest struct {
	PublicKey     string `json:"publicKey"`
	JettonAddress string `json:"jettonAddress"`
}
type WalletJettonBalanceResponse struct {
	Result int                              `json:"Result"`
	Data   *WalletJettonBalanceResponseData `json:"Data"`
}
type WalletJettonBalanceResponseData struct {
	PublicKey     *string `json:"publicKey"`
	JettonAddress *string `json:"jettonAddress"`
	Balance       *string `json:"balance"`
}

// ==============================================================================
type WalletSendRequest struct {
	FromPrivateKey string  `json:"fromPrivateKey"`
	ToPublicKey    string  `json:"toPublicKey"`
	Amount         float64 `json:"amount"`
}
type WalletSendResponse struct {
	Result int                     `json:"Result"`
	Data   *WalletSendResponseData `json:"Data"`
}
type WalletSendResponseData struct {
	TransactionHash *string `json:"transactionHash"`
}

// ==============================================================================
type WalletJettonSendRequest struct {
	FromPrivateKey string  `json:"fromPrivateKey"`
	ToPublicKey    string  `json:"toPublicKey"`
	JettonAddress  string  `json:"jettonAddress"`
	Amount         float64 `json:"amount"`
}
type WalletJettonSendResponse struct {
	Result int                           `json:"Result"`
	Data   *WalletJettonSendResponseData `json:"Data"`
}
type WalletJettonSendResponseData struct {
	TransactionHash *string `json:"transactionHash"`
}

// ==============================================================================
type GasBalanceRequest struct {
	UserId string `json:"userId"`
}
type GasBalanceResponse struct {
	Result int                       `json:"Result"`
	Data   []*GasBalanceResponseData `json:"Data"`
}

/*
*
CREATE TABLE `gas_balance` (

	`user_id` varchar(255) NOT NULL,
	`balance` decimal(30,18) DEFAULT '0.000000000000000000',
	`updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	PRIMARY KEY (`user_id`)

) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
*
*/
type GasBalanceResponseData struct {
	UserId    *string `db:"user_id" json:"user_id"`
	Balance   *string `db:"balance" json:"balance"`
	UpdatedAt *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
type GasFeesRequest struct{}
type GasFeesResponse struct {
	Result int                    `json:"Result"`
	Data   []*GasFeesResponseData `json:"Data"`
}

/*
CREATE TABLE `gas_fees` (

	`fee_id` int NOT NULL AUTO_INCREMENT,
	`fee_amount` decimal(30,18) NOT NULL,
	`created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
	`updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	PRIMARY KEY (`fee_id`)

) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
*/
type GasFeesResponseData struct {
	FeeId     *int    `db:"fee_id" json:"fee_id"`
	FeeAmount *string `db:"fee_amount" json:"fee_amount"`
	CreatedAt *string `db:"created_at" json:"created_at"`
	UpdatedAt *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
type GasDepositRequest struct {
	WalletAddress   string  `json:"walletAddress"`
	Amount          float64 `json:"amount"`
	TransactionHash string  `json:"transactionHash"`
	DepositTime     int32   `json:"depositTime"`
}
type GasDepositResponse struct {
	Result int                       `json:"Result"`
	Data   []*GasDepositResponseData `json:"Data"`
}
type GasDepositResponseData struct {
	UserId    *string `db:"user_id" json:"user_id"`
	Balance   *string `db:"balance" json:"balance"`
	UpdatedAt *string `db:"updated_at" json:"updated_at"`
}

// ==============================================================================
type GasDepositHistoryRequest struct {
	UserId string `json:"userId"`
}
type GasDepositHistoryResponse struct {
	Result int                              `json:"Result"`
	Data   []*GasDepositHistoryResponseData `json:"Data"`
}

/*
CREATE TABLE `gas_transactions` (
  `transaction_id` int NOT NULL AUTO_INCREMENT,
  `user_id` varchar(255) DEFAULT NULL,
  `amount` decimal(30,18) NOT NULL,
  `type` varchar(50) NOT NULL,
  `wallet_address` varchar(255) DEFAULT NULL,
  `transaction_hash` varchar(255) DEFAULT NULL,
  `before_balance` decimal(30,18) DEFAULT NULL,
  `after_balance` decimal(30,18) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`transaction_id`),
  UNIQUE KEY `transaction_hash` (`transaction_hash`),
  KEY `idx_wallet_address` (`wallet_address`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
*/
// transaction_id, amount, type, transaction_hash, before_balance, after_balance, created_at
type GasDepositHistoryResponseData struct {
	TransactionId   *int    `db:"transaction_id" json:"transaction_id"`
	Amount          *string `db:"amount" json:"amount"`
	Type            *string `db:"type" json:"type"`
	TransactionHash *string `db:"transaction_hash" json:"transaction_hash"`
	BeforeBalance   *string `db:"before_balance" json:"before_balance"`
	AfterBalance    *string `db:"after_balance" json:"after_balance"`
	CreatedAt       *string `db:"created_at" json:"created_at"`
}

// ==============================================================================
type ChipsPurchaseWithJettonCoinRequest struct {
	UserId string `json:"userId"` //
	// chipAmount,         //  구입하는 칩수량
	BeforeBalance float64 `json:"beforeBalance"` //  구입전 칩수량
	// currencyAmount      //  구입에 사용하는 코인 수량
	PurchaseProductId string `json:"purchaseProductId"` // 구입하는 제품 ID
}
type ChipsPurchaseWithJettonCoinResponse struct {
	Result int                                        `json:"Result"`
	Data   []*ChipsPurchaseWithJettonCoinResponseData `json:"Data"`
}

/*
SELECT

	p_user_id AS user_id,
	'purchase' AS transaction_type,
	'jetton_coin' AS currency_type,
	p_chip_amount AS chip_amount,
	p_currency_amount AS currency_amount,
	p_before_balance AS before_balance,
	p_before_balance + p_chip_amount AS after_balance,
	CURRENT_TIMESTAMP AS transaction_time;
*/
type ChipsPurchaseWithJettonCoinResponseData struct {
	UserId          *string `db:"user_id" json:"user_id"`
	TransactionType *string `db:"transaction_type" json:"transaction_type"`
	CurrencyType    *string `db:"currency_type" json:"currency_type"`
	ChipAmount      *string `db:"chip_amount" json:"chip_amount"`
	CurrencyAmount  *string `db:"currency_amount" json:"currency_amount"`
	BeforeBalance   *string `db:"before_balance" json:"before_balance"`
	AfterBalance    *string `db:"after_balance" json:"after_balance"`
	TransactionTime *string `db:"transaction_time" json:"transaction_time"`
}

// ==============================================================================
type ChipsConvertChipsToJettonCoinRequest struct {
	UserId string `json:"userId"` //
	// chipAmount,         //  교환하는 칩 수량
	BeforeBalance float64 `json:"beforeBalance"` //  교환전 칩 수량
	// currencyAmount      //  교환된 가능한 코인 수량
	PurchaseProductId string `json:"purchaseProductId"` //  교환하는 제품 ID
}
type ChipsConvertChipsToJettonCoinResponse struct {
	Result int                                          `json:"Result"`
	Data   []*ChipsConvertChipsToJettonCoinResponseData `json:"Data"`
}

/*
SELECT
p_user_id AS user_id,
'convert_to_jetton' AS type,
'jetton_coin' AS currency_type,
p_currency_amount AS chip_amount,
p_coin_amount AS currency_amount,
p_before_balance AS before_balance,
p_before_balance - p_currency_amount AS after_balance,
CURRENT_TIMESTAMP AS created_at;
*/
type ChipsConvertChipsToJettonCoinResponseData struct {
	UserId         *string `db:"user_id" json:"user_id"`
	Type           *string `db:"type" json:"type"`
	CurrencyType   *string `db:"currency_type" json:"currency_type"`
	ChipAmount     *string `db:"chip_amount" json:"chip_amount"`
	CurrencyAmount *string `db:"currency_amount" json:"currency_amount"`
	BeforeBalance  *string `db:"before_balance" json:"before_balance"`
	AfterBalance   *string `db:"after_balance" json:"after_balance"`
	CreatedAt      *string `db:"created_at" json:"created_at"`
}

// ==============================================================================
type ChipsConvertHistoryRequest struct {
	UserId string `json:"userId"`
}
type ChipsConvertHistoryResponse struct {
	Result int                                `json:"Result"`
	Data   []*ChipsConvertHistoryResponseData `json:"Data"`
}

/*
CREATE TABLE `chips_transactions` (

	`transaction_id` int NOT NULL AUTO_INCREMENT,
	`user_id` varchar(255) NOT NULL,
	`type` varchar(50) NOT NULL,
	`currency_type` varchar(50) NOT NULL,
	`chip_amount` decimal(30,18) NOT NULL,
	`currency_amount` decimal(30,18) NOT NULL,
	`before_balance` decimal(30,18) NOT NULL,
	`after_balance` decimal(30,18) NOT NULL,
	`created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (`transaction_id`)

) ENGINE=InnoDB AUTO_INCREMENT=11 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

SELECT transaction_id, user_id, chip_amount, currency_amount, created_at
FROM chips_transactions
WHERE user_id = p_user_id

	AND type = 'convert_to_jetton'
	AND currency_type = 'jetton_coin'

ORDER BY created_at DESC
LIMIT 10;
*/
type ChipsConvertHistoryResponseData struct {
	TransactionId  *int    `db:"transaction_id" json:"transaction_id"`
	UserId         *string `db:"user_id" json:"user_id"`
	ChipAmount     *string `db:"chip_amount" json:"chip_amount"`
	CurrencyAmount *string `db:"currency_amount" json:"currency_amount"`
	CreatedAt      *string `db:"created_at" json:"created_at"`
}

// ==============================================================================
type JettonProductSelectRequest struct{}
type JettonProductSelectResponse struct {
	Result int                                `json:"Result"`
	Data   []*JettonProductSelectResponseData `json:"Data"`
}

/*
SELECT

	    recNo, product_id, product_type, product_status, price_label, price, currency, language, title, description,image_url, promo_image_url,
	    subscription, chip_increase
	FROM
	    jetton_products
	WHERE
	    product_status = 'ACTIVE'
	ORDER BY
	    price;

CREATE TABLE `jetton_products` (

	`recNo` int NOT NULL AUTO_INCREMENT,
	`product_id` varchar(255) NOT NULL,
	`product_type` varchar(50) NOT NULL,
	`product_status` varchar(50) NOT NULL,
	`price_label` varchar(50) NOT NULL,
	`price` decimal(10,2) NOT NULL,
	`currency` varchar(10) NOT NULL,
	`language` varchar(10) NOT NULL,
	`title` varchar(255) NOT NULL,
	`description` text NOT NULL,
	`image_url` text,
	`promo_image_url` text,
	`subscription` varchar(50) DEFAULT NULL,
	`chip_increase` int NOT NULL,
	PRIMARY KEY (`recNo`)

) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
*/
type JettonProductSelectResponseData struct {
	RecNo         *int    `db:"recNo" json:"recNo"`
	ProductId     *string `db:"product_id" json:"product_id"`
	ProductType   *string `db:"product_type" json:"product_type"`
	ProductStatus *string `db:"product_status" json:"product_status"`
	PriceLabel    *string `db:"price_label" json:"price_label"`
	Price         *string `db:"price" json:"price"`
	Currency      *string `db:"currency" json:"currencytatus"`
	Language      *string `db:"language" json:"language"`
	Title         *string `db:"title" json:"title"`
	Description   *string `db:"description" json:"description"`
	ImageUrl      *string `db:"image_url" json:"image_url"`
	PromoImageUrl *string `db:"promo_image_url" json:"promo_image_url"`
	SubScription  *string `db:"subscription" json:"subscription"`
	ChipIncrease  *int    `db:"chip_increase" json:"chip_ncrease"`
}

// ==============================================================================
type ChipProductSelectRequest struct{}
type ChipProductSelectResponse struct {
	Result int                              `json:"Result"`
	Data   []*ChipProductSelectResponseData `json:"Data"`
}

/*
SELECT

	    recNo,
	    product_id,
	    product_type,
	    product_status,
	    price_label,
	    price,
	    currency,
	    language,
	    title,
	    description,
	    image_url,
	    promo_image_url,
	    subscription,
	    jetton_coin_increase
	FROM
	    chip_products
	WHERE
	    product_status = 'ACTIVE'
	ORDER BY
	    price;
*/
type ChipProductSelectResponseData struct {
	RecNo              *int    `db:"recNo" json:"recNo"`
	ProductId          *string `db:"product_id" json:"product_id"`
	ProductType        *string `db:"product_type" json:"product_type"`
	ProductStatus      *string `db:"product_status" json:"product_status"`
	PriceLabel         *string `db:"price_label" json:"price_label"`
	Price              *string `db:"price" json:"price"`
	Currency           *string `db:"currency" json:"currency"`
	Language           *string `db:"language" json:"language"`
	Title              *string `db:"title" json:"title"`
	Description        *string `db:"description" json:"description"`
	ImageUrl           *string `db:"image_url" json:"image_url"`
	PromoImageUrl      *string `db:"promo_image_url" json:"promo_image_url"`
	SubScription       *string `db:"subscription" json:"subscription"`
	JettonCoinIncrease *int    `db:"jetton_coin_increase" json:"jetton_coin_increase"`
}
