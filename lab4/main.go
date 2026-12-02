package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// averageAge принимает карту людей (имя → возраст)
// и возвращает средний возраст всех.
func averageAge(people map[string]int) float64 {
	// Если карта пустая — возвращаем 0, иначе будет деление на 0
	if len(people) == 0 {
		return 0
	}

	sum := 0

	// Идём по карте: ключ — имя, значение — возраст.
	// Имя нам не нужно, поэтому ставим _
	for _, age := range people {
		sum = sum + age
	}

	average := float64(sum) / float64(len(people))
	return average
}

// deleteByName удаляет запись из карты по имени.
func deleteByName(people map[string]int, name string) {
	delete(people, name)
}

// reverseInts возвращает новый срез чисел в обратном порядке.
func reverseInts(nums []int) []int {
	result := make([]int, len(nums))

	for i := 0; i < len(nums); i++ {
		result[len(nums)-1-i] = nums[i]
	}

	return result
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// 1. Карта с именами и возрастами
	people := map[string]int{
		"Анна":  22,
		"Иван":  25,
		"Мария": 20,
	}

	// Добавляем нового человека
	people["Пётр"] = 30

	fmt.Println("Все люди:")
	for name, age := range people {
		fmt.Println(" ", name, "-", age)
	}

	// 2. Средний возраст
	avg := averageAge(people)
	fmt.Printf("Средний возраст: %.2f\n", avg)

	// 3. Удаление по имени
	deleteByName(people, "Иван")
	fmt.Println("После удаления Ивана:")
	for name, age := range people {
		fmt.Println(" ", name, "-", age)
	}

	// 4. Строка в верхнем регистре
	fmt.Print("Введите строку: ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)

	upper := strings.ToUpper(text)
	fmt.Println("В верхнем регистре:", upper)

	// 5. Сумма введённых чисел
	fmt.Print("Введите числа через пробел: ")
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	parts := strings.Fields(line)

	sum := 0

	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err == nil {
			sum = sum + num
		}
	}

	fmt.Println("Сумма:", sum)

	// 6. Массив чисел в обратном порядке
	nums := make([]int, 0)

	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err == nil {
			nums = append(nums, num)
		}
	}

	reversed := reverseInts(nums)
	fmt.Println("Числа в обратном порядке:", reversed)
}