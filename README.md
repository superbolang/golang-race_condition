# golang - race condition 

A race condition in Go occurs when ***multiple goroutines concurrently access shared data***, and at least one of those goroutines modifies the data, without proper synchronization. The outcome of the program in such a scenario becomes unpredictable and dependent on the non-deterministic order in which the goroutines are executed. This can lead to incorrect results, data corruption, or even program crashes. 
This is a project to practice race condition in golang. Here is the scenario:  

A bank account is accessed with deposit and withdrawal activity. We will create a scenario of race condition and multiple way to handle it.  

- Synchronous/sequential process.  
  Simulate adding and substracting amount of balance in sequential order.  

- Simulate using goroutine.  
  This is where the race condition begin, the final balance is vary in every execution.  

- Handle race condition with mutex.  
  The simplest way to handle race condition, lock and unlock method in mutex allow only read/write by one goroutine at a time.  

- Handle race condition with rwmutex.  
  Similar to mutex, but rwmutex is more suitable if we have a case where read method is used more than write method.  

- Handle race condition with channel.  
  Channel is a way to communicate between goroutine, it also can be used for synchronization between goroutine. An unbeffered channel (channel with no initial size) will wait for a receiver ready before allow sending another goroutine. Buffered channel only wait if the capacity is full.  
  ```go
  // unbuffered channel
  msg := make(chan string)
  
  go func(){
    msg <- "text message" // send value to channel, by default this process will block until a receiver ready
  }()
  
  receiver := <- msg // receive value from channel
  fmt.Println(receiver)

  // buffered channel
  msgs := make(chan string, 2)
	
  for i := range 2 {
		go func() { msgs <- fmt.Sprintf("Text %d", i) }()
	}

  for range 2 {
	  fmt.Println(<- msgs) // buffered channel doesn't wait for a receiver
  }
  ```
  
## How to use  
  
Simply comment or uncomment each function in the main, or uncomment all if you want to run all functions. For simulation using normal goroutine you might consider using race flag to observe the race condition. 
  ```go
  go run -race main.go
  ```
If you want to observe performance/speed, consider removing the writeFile function. 

## Expected value  

All function will have same expected balance and final balance except this:

🚀 raceExample()  
Final balance will be different in every execution. 

🚀 delayExample()  
This is not a way to handle race condition, but rather a function to simulate real-world concurrency and testing for race condition. 

## Use case  

 **Approach** | **Best For** | **Pros** | **Cons** 
---|---|---|---
 sync.Mutex | Simple shared state | Easy to use, explicit control | Can block, prone to misuse 
 sync.RWMutex | Read-heavy workloads | High read throughput | Writers block all readers 
 Channels | Serialized/event-driven systems | Idiomatic, avoids shared state | Can bottleneck under load 
 Random Delays | Stress testing/simulation | Reveals hidden bugs | Not deterministic 

