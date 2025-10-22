package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int) {
	for n := range jobs {
		results <- n
	}
}

func sensor(nome string, dados chan<- string) {
	for i := 1; i <= 5; i++ { // envia 5 leituras
		valor := rand.Float64() * 100
		dados <- fmt.Sprintf("%s: %.2f", nome, valor)
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
	}
}

// ----------Questão 1-------------------
func main() {
	jobs := make(chan int)
	results := make(chan int)
	var wg sync.WaitGroup

	fmt.Println("Iniciando o programa")

	// mensagens := []string{"Ola", "do", "Go", "com", "goroutines!"}

	// for i, msg := range mensagens {
	// 	go func(indice int, texto string) {
	// 		fmt.Printf("Goroutine %d: %s\n", indice, texto)
	// 	}(i, msg)
	// }

	// time.Sleep(500 * time.Millisecond)
	// fmt.Println("Fim do programa")

	go func() {
		worker(1, jobs, results)
		close(results)
	}()

	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
	}()

	go func() {
		defer wg.Done()
		for i := 11; i <= 20; i++ {
			jobs <- i
		}
	}()

	go func() {
		wg.Wait()
		close(jobs)
	}()

	for r := range results {
		fmt.Println("resultado:", r)
	}

	fmt.Println("fim")

	//-------------Questão 2--------------------------

	dados := make(chan string)
	done := make(chan bool)

	go func() {
		sensor("Temperatura", dados)
		done <- true
	}()

	go func() {
		sensor("Pressão", dados)
		done <- true
	}()

	go func() {
		sensor("Umidade", dados)
		done <- true
	}()

	sensoresAtivos := 3

	for sensoresAtivos > 0 {
		select {
		case leitura := <-dados:
			fmt.Println("Recebido ", leitura)
		case <-done:
			sensoresAtivos--
		}
	}

	fmt.Println("Todos os sensores finalizaram")

}
