package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func fact(n int) {
	res := 1
	for i := 2; i <= n; i++ {
		res *= i
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println("[Пункт 1] Факториал", n, "=", res)
}

func randomNumbers() {
	for i := 0; i < 3; i++ {
		fmt.Println("[Пункт 1] Случайное число:", rand.Intn(100))
		time.Sleep(150 * time.Millisecond)
	}
}

func sumSeries() {
	sum := 0
	for i := 1; i <= 5; i++ {
		sum += i
		time.Sleep(120 * time.Millisecond)
	}
	fmt.Println("[Пункт 1] Сумма ряда:", sum)
}

func generateFib(n int, ch chan int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

type safeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *safeCounter) increment() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

type request struct {
	a, b float64
	op   string
}

type response struct {
	result float64
	err    error
}

func calculatorWorker(reqCh <-chan request, resCh chan<- response, wg *sync.WaitGroup) {
	defer wg.Done()
	for r := range reqCh {
		var res response
		switch r.op {
		case "+":
			res.result = r.a + r.b
		case "-":
			res.result = r.a - r.b
		case "*":
			res.result = r.a * r.b
		case "/":
			if r.b == 0 {
				res.err = fmt.Errorf("деление на ноль")
			} else {
				res.result = r.a / r.b
			}
		default:
			res.err = fmt.Errorf("неизвестная операция")
		}
		resCh <- res
	}
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for text := range jobs {
		time.Sleep(100 * time.Millisecond)
		reversed := reverseString(text)
		results <- fmt.Sprintf("Воркер %d: '%s' -> '%s'", id, text, reversed)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("--- Пункт 1: Горутины ---")
	go fact(5)
	go randomNumbers()
	go sumSeries()
	time.Sleep(1 * time.Second)

	
	fibCh := make(chan int)
	go generateFib(10, fibCh)
	fmt.Print("Числа Фибоначчи: ")
	for num := range fibCh {
		fmt.Print(num, " ")
	}
	fmt.Println()

	fmt.Println("\n--- Пункт 3: Select ---")
	ch1 := make(chan int)
	ch2 := make(chan string)

	go func() {
		for i := 0; i < 5; i++ {
			ch1 <- rand.Intn(100)
			time.Sleep(100 * time.Millisecond)
		}
		close(ch1)
	}()

	go func() {
		for num := range ch1 {
			if num%2 == 0 {
				ch2 <- fmt.Sprintf("Число %d чётное", num)
			} else {
				ch2 <- fmt.Sprintf("Число %d нечётное", num)
			}
		}
		close(ch2)
	}()

	for {
		select {
		case num, ok := <-ch1:
			if !ok {
				ch1 = nil
			} else {
				fmt.Println("Получено число:", num)
			}
		case msg, ok := <-ch2:
			if !ok {
				ch2 = nil
			} else {
				fmt.Println(msg)
			}
		}
		if ch1 == nil && ch2 == nil {
			break
		}
	}

	fmt.Println("\n--- Пункт 4: Мьютексы ---")
	counter := safeCounter{}
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.increment()
		}()
	}
	wg.Wait()
	fmt.Println("Итоговый счётчик (с мьютексом):", counter.count)

	fmt.Println("\n--- Пункт 5: Калькулятор ---")
	reqCh := make(chan request)
	resCh := make(chan response)
	var calcWg sync.WaitGroup

	for i := 0; i < 3; i++ {
		calcWg.Add(1)
		go calculatorWorker(reqCh, resCh, &calcWg)
	}

	queries := []request{
		{a: 10, b: 5, op: "+"},
		{a: 10, b: 5, op: "-"},
		{a: 10, b: 5, op: "*"},
		{a: 10, b: 5, op: "/"},
		{a: 10, b: 0, op: "/"},
	}

	go func() {
		for _, q := range queries {
			reqCh <- q
		}
		close(reqCh)
	}()

	for i := 0; i < len(queries); i++ {
		res := <-resCh
		if res.err != nil {
			fmt.Println("Ошибка:", res.err)
		} else {
			fmt.Printf("Результат: %.2f\n", res.result)
		}
	}
	calcWg.Wait()

	fmt.Println("\n--- Пункт 6: Пул воркеров ---")
	jobs := make(chan string, 5)
	results := make(chan string, 5)
	var poolWg sync.WaitGroup

	for w := 1; w <= 3; w++ {
		poolWg.Add(1)
		go worker(w, jobs, results, &poolWg)
	}

	tasks := []string{"привет", "мир", "голанг", "канал", "горутина"}
	for _, task := range tasks {
		jobs <- task
	}
	close(jobs)

	go func() {
		poolWg.Wait()
		close(results)
	}()

	for res := range results {
		fmt.Println(res)
	}

	fmt.Println("\nПрограмма завершена.")
}