package calculator

// EvenOrOdd は整数を受け取り、その数が偶数か奇数かを文字列で返します。
//
// Parameters:
//   - n: 判定する整数
//
// Returns:
//   - "even": nが偶数の場合
//   - "odd": nが奇数の場合
func EvenOrOdd(n int) string {
	if n%2 == 0 {
		return "even"
	} else {
		return "odd"
	}
}

// IsEven は与えられた整数が偶数かどうかを判定します。
//
// Parameters:
//   - n: 判定対象の整数
//
// Returns:
//   - bool: nが偶数の場合はtrue、奇数の場合はfalse
//
// Example:
//
//	IsEven(2) // returns true
//	IsEven(3) // returns false
func IsEven(n int) bool {
	return n%2 == 0
}

// IsPositive は与えられた整数が正の数かどうかを判定します（Sample1機能）。
//
// Parameters:
//   - n: 判定対象の整数
//
// Returns:
//   - bool: nが正の数の場合はtrue、0以下の場合はfalse
//
// Example:
//
//	IsPositive(1)  // returns true
//	IsPositive(0)  // returns false
//	IsPositive(-1) // returns false
func IsPositive(n int) bool {
	return n > 0
}
