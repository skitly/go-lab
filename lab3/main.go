package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Factorial(n int) int {
	if n < 0 {
		return 0
	}

	// Начинаем с 1 — нейтральное число для умножения
	result := 1

	// Умножаем result на каждое число от 2 до n
	for i := 2; i <= n; i++ {
		result = result * i
	}

	return result
}

// переворачивает строку
func Reverse(s string) string {
	// Превращаем строку в список символов
	runes := []rune(s)

	i := 0
	j := len(runes) - 1

	for i < j {
		// Меняем местами символы
		runes[i], runes[j] = runes[j], runes[i]

		// Двигаем указатели
		i = i + 1
		j = j - 1
	}

	return string(runes)
}

func main() {
	// Инструмент для чтения с клавиатуры
	reader := bufio.NewReader(os.Stdin)

	// 1 и 2. Факториал
	fmt.Print("Введите число для факториала: ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	n, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Ошибка: введите целое число")
		return
	}

	result := Factorial(n)
	fmt.Println("Факториал", n, "равен", result)

	// 3. Переворот строки
	fmt.Print("Введите строку для переворота: ")

	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)

	reversed := Reverse(text)
	fmt.Println("Перевёрнутая строка:", reversed)

	// 4. Массив из 5 целых чисел

	var arr [5]int

	arr[0] = 10
	arr[1] = 20
	arr[2] = 30
	arr[3] = 40
	arr[4] = 50

	fmt.Println("Массив:", arr)

	// добавление и удаление элементов
	slice := arr[:]
	fmt.Println("Срез из массива:", slice)

	// Добавление
	slice = append(slice, 60)
	slice = append(slice, 70)
	fmt.Println("После добавления 60 и 70:", slice)

	// Удаление элемента с индексом 2 (число 30)
	indexToDelete := 2
	slice = append(slice[:indexToDelete], slice[indexToDelete+1:]...)
	fmt.Println("После удаления индекса 2:", slice)

	// 6. Срез строк: найти самую длинную
	words := []string{"яблоко", "банан", "апельсин", "киви"}

	longest := ""
	for _, word := range words {
		if len(word) > len(longest) {
			longest = word
		}
	}

	fmt.Println("Слова:", words)
	fmt.Println("Самая длинная строка:", longest)
}
