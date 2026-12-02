package main

import (
	"crypto/sha256"
	"fmt"
	"strconv"
)

func main() {
	var numDecimal int = 42
	var numOctal int = 052
	var numHexadecimal int = 0x2A

	var pi float64 = 3.14
	var name string = "Golang"
	var isActive bool = true
	var complexNum complex64 = 1 + 2i

	fmt.Println("Типы переменных:")
	printTypes(
		numDecimal,
		numOctal,
		numHexadecimal,
		pi,
		name,
		isActive,
		complexNum,
	)

	fmt.Println("\nОбъединённая строка:")
	combined := convertToString(
		numDecimal,
		numOctal,
		numHexadecimal,
		pi,
		name,
		isActive,
		complexNum,
	)
	fmt.Println(combined)

	fmt.Println("\nСрез рун:")
	runes := stringToRunes(combined)
	fmt.Println(runes)

	fmt.Println("\nSHA256:")
	hash := hashWithSalt(runes)
	fmt.Println(hash)
}

func printTypes(
	numDecimal int,
	numOctal int,
	numHexadecimal int,
	pi float64,
	name string,
	isActive bool,
	complexNum complex64,
) {
	fmt.Printf("numDecimal: %T\n", numDecimal)
	fmt.Printf("numOctal: %T\n", numOctal)
	fmt.Printf("numHexadecimal: %T\n", numHexadecimal)
	fmt.Printf("pi: %T\n", pi)
	fmt.Printf("name: %T\n", name)
	fmt.Printf("isActive: %T\n", isActive)
	fmt.Printf("complexNum: %T\n", complexNum)
}
func convertToString(
	numDecimal int,
	numOctal int,
	numHexadecimal int,
	pi float64,
	name string,
	isActive bool,
	complexNum complex64,
) string {
	strDecimal := strconv.Itoa(numDecimal)
	strOctal := strconv.Itoa(numOctal)
	strHexadecimal := strconv.Itoa(numHexadecimal)
	strPi := strconv.FormatFloat(pi, 'f', -1, 64)
	strName := name
	strActive := strconv.FormatBool(isActive)
	strComplex := strconv.FormatComplex(complex128(complexNum), 'f', -1, 64)

	result := strDecimal + " " +
		strOctal + " " +
		strHexadecimal + " " +
		strPi + " " +
		strName + " " +
		strActive + " " +
		strComplex

	return result
}

func stringToRunes(value string) []rune {
	return []rune(value)
}

func hashWithSalt(runes []rune) string {
	salt := []rune("go-2024")

	middle := len(runes) / 2

	result := make([]rune, 0, len(runes)+len(salt))

	result = append(result, runes[:middle]...)
	result = append(result, salt...)
	result = append(result, runes[middle:]...)

	hash := sha256.Sum256([]byte(string(result)))

	return fmt.Sprintf("%x", hash)
}
