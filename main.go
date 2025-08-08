package main

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"
)

type BankAccount struct {
	Balance int
}

func (b *BankAccount) Withdraw(amount int) {
	b.Balance -= amount
}

func (b *BankAccount) Deposit(amount int) {
	b.Balance += amount
}

// Write result to file
func writeFile(filename string, text string) {
	// Create or open existing file
	// file, err := os.Create(filename) // New file
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644) // New file or append existing
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	// Write string
	_, err = file.WriteString(text)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

}

// SIMULATE SYNCHRONOUS - SEQUENTIAL

func seqExample() {
	fileName := "logSeq.txt"
	os.Remove(fileName)
	var Doni = &BankAccount{Balance: 10000}
	start := time.Now()
	for i := range 100 {
		for range 10 {
			Doni.Withdraw(5)
			Doni.Deposit(10)
			line := fmt.Sprintf("Iterate: %d, balance: %d\n", i, Doni.Balance)
			writeFile(fileName, line)
		}
	}
	expected := 10000 - (100 * 10 * 5) + (100 * 10 * 10)
	fmt.Printf("Expected balance (sequential): %d, got: %d, executed: %v\n", expected, Doni.Balance, time.Since(start))
}

// SIMULATE RACE CONDITION

func raceExample() {
	fileName := "logRace.txt"
	os.Remove(fileName)
	var wg sync.WaitGroup
	var Doni = &BankAccount{Balance: 10000}
	start := time.Now()
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				Doni.Withdraw(5)
				Doni.Deposit(10)
				line := fmt.Sprintf("Iterate: %d, balance: %d\n", i, Doni.Balance)
				writeFile(fileName, line)
			}
		}()
	}
	wg.Wait()
	expected := 10000 - (100 * 10 * 5) + (100 * 10 * 10)
	fmt.Printf("Expected balance (race condition): %d, got: %d, executed: %v\n", expected, Doni.Balance, time.Since(start))
}

// SIMULATE MUTEX & RWMUTEX

// To simulate mutex
type BankAccountMutex struct {
	Balance int
	mu      sync.Mutex
	rw      sync.RWMutex
}

func (b *BankAccountMutex) Withdraw(amount int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Balance -= amount
}

func (b *BankAccountMutex) Deposit(amount int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Balance += amount
}

// To simulate RWMutex
func (b *BankAccountMutex) GetBalance() int {
	b.rw.RLock()
	defer b.rw.RUnlock()
	return b.Balance
}

// With mutex
func mutexExample() {
	fileName := "logMutex.txt"
	os.Remove(fileName)
	var wg sync.WaitGroup
	var Doni = &BankAccountMutex{Balance: 10000}
	start := time.Now()
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				Doni.Withdraw(5)
				Doni.Deposit(10)
				line := fmt.Sprintf("Iterate: %d, balance: %d\n", i, Doni.Balance)
				writeFile(fileName, line)
			}
		}()
	}
	wg.Wait()
	expected := 10000 - (100 * 10 * 5) + (100 * 10 * 10)
	fmt.Printf("Expected balance (mutex): %d, got: %d, executed: %v\n", expected, Doni.Balance, time.Since(start))
}

// With RWMutex
func rwmutexExample() {
	fileName := "logRWMutex.txt"
	os.Remove(fileName)
	var wg sync.WaitGroup
	var Doni = &BankAccountMutex{Balance: 10000}
	start := time.Now()

	// Simulate 1000 write
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				Doni.Withdraw(5)
				Doni.Deposit(10)
			}
		}()
	}

	// Simulate 10000 read
	for i := range 10000 {
		wg.Add(1)
		go func() {
			result := Doni.GetBalance()
			line := fmt.Sprintf("Iterate: %d, balance: %d\n", i, result)
			writeFile(fileName, line)
			wg.Done()
		}()
	}

	wg.Wait()
	expected := 10000 - (100 * 10 * 5) + (100 * 10 * 10)
	fmt.Printf("Expected balance (RWMutex): %d, got: %d, executed: %v\n", expected, Doni.Balance, time.Since(start))
}

// SIMULATE CHANNEL

type BankAccountChannel struct {
	DepositCh  chan int
	WithdrawCh chan int
	BalanceCh  chan int
}

func NewBankAccount(amount int) *BankAccountChannel {
	account := &BankAccountChannel{
		DepositCh:  make(chan int),
		WithdrawCh: make(chan int),
		BalanceCh:  make(chan int),
	}

	go func() {
		balance := amount
		for {
			select {
			case amount := <-account.DepositCh:
				balance += amount
			case amount := <-account.WithdrawCh:
				balance -= amount
			case account.BalanceCh <- balance:
			}
		}
	}()

	return account
}

func (b *BankAccountChannel) Deposit(amount int, wg *sync.WaitGroup) {
	defer wg.Done()
	b.DepositCh <- amount
}

func (b *BankAccountChannel) Withdraw(amount int, wg *sync.WaitGroup) {
	defer wg.Done()
	b.WithdrawCh <- amount
}

func (b *BankAccountChannel) GetBalance() int {
	return <-b.BalanceCh
}

// With channel
func channelExample() {
	var wg sync.WaitGroup
	var Doni = NewBankAccount(10000)
	start := time.Now()
	for range 1000 {
		wg.Add(1)
		go Doni.Withdraw(5, &wg)
	}
	for range 1000 {
		wg.Add(1)
		go Doni.Deposit(10, &wg)
	}

	wg.Wait()
	expected := 10000 + (1000 * 10) - (1000 * 5)
	fmt.Printf("Expected balance (channel): %d, got: %d, executed: %v\n", expected, Doni.GetBalance(), time.Since(start))
}

// SIMULATE WITH RANDOM DELAY

func delayExample() {
	var wg sync.WaitGroup
	var Doni = &BankAccountMutex{Balance: 10000}
	start := time.Now()
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			random := rand.Intn(10)
			time.Sleep(time.Millisecond * time.Duration(random))
			if random%2 == 0 {
				Doni.Deposit(10)
			} else {
				Doni.Withdraw(5)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("Final balance (delay test): %d, executed: %v\n", Doni.GetBalance(), time.Since(start))
}

func main() {
	seqExample()
	raceExample()
	mutexExample()
	rwmutexExample()
	channelExample()
	delayExample()
}
