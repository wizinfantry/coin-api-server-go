package utils

import (
	"fmt"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ERC-20 ABI의 메서드를 Go 인터페이스로 정의
// "balanceOf"와 "decimals" 메서드만 포함합니다.
type ERC20 interface {
	BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error)
	Decimals(opts *bind.CallOpts) (uint8, error)
}

// 실제 ERC20 인터페이스를 구현하는 struct
type ERC20Caller struct {
	abi *bind.BoundContract
}

func NewERC20Caller(contractAddress common.Address, client *ethclient.Client) *ERC20Caller {
	// 여기서는 ABI를 직접 정의하는 대신, go-ethereum의 abigen을 사용해
	// 스마트 컨트랙트 바인딩 코드를 생성하는 것이 일반적입니다.
	// 예제에서는 단순화를 위해 수동으로 ABI를 정의합니다.
	// 실제 프로젝트에서는 abigen 사용을 강력히 권장합니다.
	abi, err := NewERC20ABI(contractAddress, client)
	if err != nil {
		log.Fatalf("Failed to instantiate a ERC20 contract: %v", err)
	}
	return &ERC20Caller{abi: abi}
}

// 이 함수는 실제 ERC20 컨트랙트 바인딩 코드가 필요합니다.
// 여기서는 예시를 위해 단순화된 형태를 보여줍니다.
// 실제로는 abigen을 통해 자동 생성됩니다.
func NewERC20ABI(contractAddress common.Address, client *ethclient.Client) (*bind.BoundContract, error) {
	parsedABI, err := abi.JSON(strings.NewReader(`[{"constant":true,"inputs":[{"name":"_owner","type":"address"}],"name":"balanceOf","outputs":[{"name":"balance","type":"uint256"}],"payable":false,"stateMutability":"view","type":"function"}, {"constant":true,"inputs":[],"name":"decimals","outputs":[{"name":"","type":"uint8"}],"payable":false,"stateMutability":"view","type":"function"}]`))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(contractAddress, parsedABI, client, client, client), nil
}

func (c *ERC20Caller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := c.abi.Call(opts, &out, "balanceOf", owner)
	if err != nil {
		return nil, err
	}
	return out[0].(*big.Int), err
}

func (c *ERC20Caller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := c.abi.Call(opts, &out, "decimals")
	if err != nil {
		return 0, err
	}
	return out[0].(uint8), err
}

// ToDecimalString은 big.Int 타입의 잔액을 소수점 자릿수에 맞게 변환하여 문자열로 반환합니다.
// 입력 값에 대한 유효성 검사를 포함합니다.
func ToDecimalString(balance *big.Int, decimals uint8) (string, error) {
	// 1. balance가 nil인지 확인
	if balance == nil {
		return "", fmt.Errorf("balance cannot be nil")
	}

	// 2. decimals 값이 너무 큰지 확인 (합리적인 범위: 255는 너무 큼)
	// 보통 ERC-20 토큰의 소수점은 18을 넘지 않습니다.
	if decimals > 100 {
		return "", fmt.Errorf("unusually large decimals value: %d", decimals)
	}

	// 3. balance를 big.Float로 변환
	fBalance := new(big.Float).SetInt(balance)

	// 4. 10의 decimals 제곱을 계산
	pow10 := new(big.Float).SetInt(new(big.Int).Exp(
		big.NewInt(10),
		big.NewInt(int64(decimals)),
		nil,
	))

	// 5. fBalance를 pow10으로 나누어 최종 잔액을 계산
	finalBalance := new(big.Float).Quo(fBalance, pow10)

	// 6. 소수점 자릿수에 맞게 문자열로 포맷팅하여 반환
	return finalBalance.Text('f', int(decimals)), nil
}

// ToTokenWei는 정수 문자열로 표현된 금액과 decimals를 이용해
// 토큰의 최소 단위(wei)로 변환된 big.Int를 반환합니다.
func ToTokenWei(amount *big.Int, decimals uint8) *big.Int {
	pow10 := new(big.Int).Exp(
		big.NewInt(10),
		big.NewInt(int64(decimals)),
		nil,
	)
	return new(big.Int).Mul(amount, pow10)
}
