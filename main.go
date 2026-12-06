package main

import (
	"errors"
	"fmt"
	"strconv"
)

const USDtoEUR float64 = 0.93
const USDtoRUB float64 = 83.02
const EURtoRUB float64 = USDtoRUB / USDtoEUR

var pickedCurrency string

func main() {

	pickedCurrency = getUserInput("Введите исходную валюту(EUR/RUB/USD):", "CUR")
	userVal := getUserInput("Введите количество валюты для перевода:", "NUM")
	availableCurrency := availableCurrency()
	targetCurrency := getUserInput(fmt.Sprintf(`Введите валюту в которую хотите перевести(%v):`, availableCurrency), "CUR")

	res := calcVal(userVal, pickedCurrency, targetCurrency)

	fmt.Println("Итоговый результат:", res)
}

func calcVal(inputVal string, sourceCurrency string, targetCurrency string) float64 {

	var inputValConverted, _ = strconv.ParseFloat(inputVal, 64)

	switch {
	case sourceCurrency == "USD" && targetCurrency == "EUR":
		return inputValConverted * USDtoEUR
	case sourceCurrency == "EUR" && targetCurrency == "USD":
		return inputValConverted / USDtoEUR
	case sourceCurrency == "USD" && targetCurrency == "RUB":
		return inputValConverted * USDtoRUB
	case sourceCurrency == "RUB" && targetCurrency == "USD":
		return inputValConverted / USDtoRUB
	case sourceCurrency == "EUR" && targetCurrency == "RUB":
		return inputValConverted * EURtoRUB
	case sourceCurrency == "RUB" && targetCurrency == "EUR":
		return inputValConverted / EURtoRUB
	default:
		return 0
	}

}

func availableCurrency() string {
	switch pickedCurrency {
	case "EUR":
		return "USD, RUB"
	case "USD":
		return "EUR, RUB"
	case "RUB":
		return "USD, EUR"
	default:
		return "EUR, USD, RUB"
	}
}

func getUserInput(message string, valType string) string {
	var input string

	for true {
		fmt.Println(message)
		fmt.Scan(&input)
		var err error

		if valType == "CUR" {
			err = checkCurrency(input)
		} else {
			err = checkNumber(input)
		}

		if err == nil {
			break
		} else {
			switch err.Error() {
			case "ERROR_INVALID_INPUT":
				fmt.Println("Передана пустая строка")
			case "ERROR_INVALID_CURRENCY":
				fmt.Println("Неверно выбрана валюта, введите USD,EUR или RUB")
			case "ERROR_SAME_CURRENCY":
				fmt.Println("Валюта совпадаю, выберите другую")
			case "ERROR_NOT_A_NUMBER":
				fmt.Println("Введите число")
			case "ERROR_IS_UNDER_THEN_0":
				fmt.Println("Число должно быть больше 0")
			default:
				fmt.Println(err.Error())
			}
		}
	}

	return input
}

func checkCurrency(input string) error {
	if input == "" {
		return errors.New("ERROR_INVALID_INPUT")
	}

	if input != "EUR" && input != "RUB" && input != "USD" {
		return errors.New("ERROR_INVALID_CURRENCY")
	}

	if pickedCurrency == input {
		return errors.New("ERROR_SAME_CURRENCY")
	}

	return nil
}

func checkNumber(input string) error {
	if input == "" {
		return errors.New("ERROR_INVALID_INPUT")
	}

	var val, err = strconv.ParseFloat(input, 64)
	if err != nil {
		return errors.New("ERROR_NOT_A_NUMBER")
	}

	if val <= 0 {
		return errors.New("ERROR_IS_UNDER_THEN_0")
	}

	return nil
}
