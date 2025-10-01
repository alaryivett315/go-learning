package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func runBMICalculator() {
	fmt.Println("--------------------- Расчет ИМТ ---------------------")
	fmt.Println("[i] Для завершения введите exit")
	fmt.Println("[i] Для того, чтобы начать сначала, введите restart")
	fmt.Println("------------------------------------------------------")

	height, exit, restart := getInputIntVal("Ваш рост в см", 1, 300)
	if exit {
		return
	}
	if restart {
		runBMICalculator()
		return
	}

	weight, exit, restart := getInputIntVal("Ваш вес в кг", 1, 500)
	if exit {
		return
	}
	if restart {
		runBMICalculator()
		return
	}

	bmi, textRes := calcBMI(height, weight)

	fmt.Printf("Ваш ИМТ %g. %s.\n", math.Round(bmi*10)/10, textRes)

	input := ""

	fmt.Println("[i] Чтобы рассчитать ИМТ снова, введите restart")
	fmt.Println("[i] Чтобы выйти, введите exit")
	fmt.Fscan(os.Stdin, &input)

	if input == "restart" {
		runBMICalculator()
	} else {
		return
	}
}

func calcBMI(height float64, weight float64) (bmi float64, textRes string) {
	bmi = weight / math.Pow(height/100, 2)

	textRes = ""
	if bmi <= 16 {
		textRes = "Выраженный дефицит массы тела"
	} else if 16 < bmi && bmi <= 18.5 {
		textRes = "Недостаточная масса тела"
	} else if 18.5 < bmi && bmi <= 25 {
		textRes = "Нормальная масса тела"
	} else if 25 < bmi && bmi <= 30 {
		textRes = "Избыточная масса тела (предожирение)"
	} else if 30 < bmi && bmi <= 35 {
		textRes = "Ожирение первой степени"
	} else if 35 < bmi && bmi <= 40 {
		textRes = "Ожирение второй степени"
	} else if 40 < bmi {
		textRes = "Ожирение третьей степени"
	}

	return
}

func getInputIntVal(label string, minVal float64, maxVal float64) (val float64, exit bool, restart bool) {
	var input string

	val = 0.0
	exit = false
	restart = false

	for val == 0.0 {
		fmt.Print(label, ": ")
		fmt.Fscan(os.Stdin, &input)

		if input == "exit" {
			exit = true
			break
		} else if input == "restart" {
			restart = true
			break
		}

		num, err := strconv.ParseFloat(input, 64)
		if err != nil || num < minVal || num > maxVal {
			fmt.Printf("[!] Некорректное значение: %s. Введите число от %g до %g.\n", input, minVal, maxVal)
		} else {
			val = num
		}
	}

	return
}
