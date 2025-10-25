package features

type Feature struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Code        string `json:"code"`
	Category    string `json:"category"`
}

func GetCatalog() []Feature {
	return []Feature{
		{
			ID:          "hello-world",
			Title:       "Hello World",
			Description: "The classic first program. Go uses the fmt package for formatted I/O.",
			Category:    "Basics",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("Welcome to Go!")
}`,
		},
		{
			ID:          "variables",
			Title:       "Variables & Constants",
			Description: "Go has multiple ways to declare variables. Constants are declared with const.",
			Category:    "Basics",
			Code: `package main

import "fmt"

func main() {
	// Variable declaration with type
	var name string = "Go"
	
	// Type inference
	var version = 1.23
	
	// Short declaration (inside functions only)
	year := 2025
	
	// Constants
	const pi = 3.14159
	
	fmt.Printf("Language: %s\n", name)
	fmt.Printf("Version: %.2f\n", version)
	fmt.Printf("Year: %d\n", year)
	fmt.Printf("Pi: %.5f\n", pi)
}`,
		},
		{
			ID:          "functions",
			Title:       "Functions & Multiple Returns",
			Description: "Functions can return multiple values, a key feature of Go.",
			Category:    "Basics",
			Code: `package main

import "fmt"

// Function with multiple return values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Named return values
func getCoordinates() (x, y int) {
	x = 10
	y = 20
	return // naked return
}

func main() {
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 2 =", result)
	}
	
	x, y := getCoordinates()
	fmt.Printf("Coordinates: (%d, %d)\n", x, y)
}`,
		},
		{
			ID:          "structs",
			Title:       "Structs & Methods",
			Description: "Structs are typed collections of fields. Methods can be defined on structs.",
			Category:    "Types",
			Code: `package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

// Method with value receiver
func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s", p.Name)
}

// Method with pointer receiver (can modify the struct)
func (p *Person) HaveBirthday() {
	p.Age++
}

func main() {
	person := Person{Name: "Alice", Age: 30}
	fmt.Println(person.Greet())
	
	person.HaveBirthday()
	fmt.Printf("%s is now %d years old\n", person.Name, person.Age)
}`,
		},
		{
			ID:          "interfaces",
			Title:       "Interfaces",
			Description: "Interfaces define behavior. Types implement interfaces implicitly.",
			Category:    "Types",
			Code: `package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return "Woof!"
}

type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return "Meow!"
}

func makeSound(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	dog := Dog{Name: "Buddy"}
	cat := Cat{Name: "Whiskers"}
	
	makeSound(dog)
	makeSound(cat)
}`,
		},
		{
			ID:          "goroutines",
			Title:       "Goroutines",
			Description: "Goroutines are lightweight threads managed by Go runtime. Use 'go' keyword to launch.",
			Category:    "Concurrency",
			Code: `package main

import (
	"fmt"
	"time"
)

func sayHello(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("Hello from %s (%d)\n", name, i+1)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	// Launch goroutines
	go sayHello("goroutine-1")
	go sayHello("goroutine-2")
	
	// Main function continues
	sayHello("main")
	
	// Wait a bit for goroutines to finish
	time.Sleep(400 * time.Millisecond)
}`,
		},
		{
			ID:          "channels",
			Title:       "Channels",
			Description: "Channels are typed conduits for communication between goroutines.",
			Category:    "Concurrency",
			Code: `package main

import "fmt"

func sum(numbers []int, result chan int) {
	sum := 0
	for _, num := range numbers {
		sum += num
	}
	result <- sum // Send sum to channel
}

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6}
	
	resultChan := make(chan int)
	
	go sum(numbers[:len(numbers)/2], resultChan)
	go sum(numbers[len(numbers)/2:], resultChan)
	
	// Receive from channel
	sum1 := <-resultChan
	sum2 := <-resultChan
	
	fmt.Println("Sum 1:", sum1)
	fmt.Println("Sum 2:", sum2)
	fmt.Println("Total:", sum1+sum2)
}`,
		},
		{
			ID:          "select",
			Title:       "Select Statement",
			Description: "Select lets a goroutine wait on multiple channel operations.",
			Category:    "Concurrency",
			Code: `package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)
	
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "Message from channel 1"
	}()
	
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "Message from channel 2"
	}()
	
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		case <-time.After(300 * time.Millisecond):
			fmt.Println("Timeout!")
		}
	}
}`,
		},
		{
			ID:          "waitgroups",
			Title:       "WaitGroups",
			Description: "WaitGroups wait for a collection of goroutines to finish executing.",
			Category:    "Concurrency",
			Code: `package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // Decrement counter when done
	
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup
	
	for i := 1; i <= 3; i++ {
		wg.Add(1) // Increment counter
		go worker(i, &wg)
	}
	
	wg.Wait() // Block until counter is 0
	fmt.Println("All workers completed!")
}`,
		},
		{
			ID:          "mutexes",
			Title:       "Mutexes",
			Description: "Mutexes provide safe concurrent access to shared data.",
			Category:    "Concurrency",
			Code: `package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func main() {
	counter := &Counter{}
	var wg sync.WaitGroup
	
	// Launch 1000 goroutines
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}
	
	wg.Wait()
	fmt.Printf("Final counter value: %d\n", counter.Value())
}`,
		},
		{
			ID:          "defer",
			Title:       "Defer",
			Description: "Defer schedules a function call to run after the surrounding function completes.",
			Category:    "Control Flow",
			Code: `package main

import "fmt"

func main() {
	fmt.Println("Start")
	
	defer fmt.Println("This runs last (3)")
	defer fmt.Println("This runs second (2)")
	defer fmt.Println("This runs first (1)")
	
	fmt.Println("Middle")
	fmt.Println("End")
	
	// Deferred calls execute in LIFO order
}`,
		},
		{
			ID:          "panic-recover",
			Title:       "Panic & Recover",
			Description: "Panic stops normal execution, recover regains control of a panicking goroutine.",
			Category:    "Control Flow",
			Code: `package main

import "fmt"

func riskyFunction() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	
	fmt.Println("About to panic...")
	panic("Something went wrong!")
	fmt.Println("This won't print")
}

func main() {
	riskyFunction()
	fmt.Println("Program continues after recovery")
}`,
		},
		{
			ID:          "errors",
			Title:       "Error Handling",
			Description: "Go uses explicit error return values instead of exceptions.",
			Category:    "Control Flow",
			Code: `package main

import (
	"errors"
	"fmt"
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func main() {
	// Check error explicitly
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("10 / 2 =", result)
	
	// Error case
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}
}`,
		},
		{
			ID:          "pointers",
			Title:       "Pointers",
			Description: "Pointers hold memory addresses. Use & to get address, * to dereference.",
			Category:    "Types",
			Code: `package main

import "fmt"

func modifyValue(x int) {
	x = 100 // Only modifies local copy
}

func modifyPointer(x *int) {
	*x = 100 // Modifies original value
}

func main() {
	num := 42
	fmt.Println("Original:", num)
	
	modifyValue(num)
	fmt.Println("After modifyValue:", num)
	
	modifyPointer(&num)
	fmt.Println("After modifyPointer:", num)
	
	// Pointer operations
	ptr := &num
	fmt.Printf("Address: %p, Value: %d\n", ptr, *ptr)
}`,
		},
		{
			ID:          "slices",
			Title:       "Slices & Append",
			Description: "Slices are dynamic, flexible views into arrays.",
			Category:    "Collections",
			Code: `package main

import "fmt"

func main() {
	// Create slice
	numbers := []int{1, 2, 3}
	fmt.Println("Initial:", numbers)
	
	// Append elements
	numbers = append(numbers, 4, 5)
	fmt.Println("After append:", numbers)
	
	// Slicing
	subset := numbers[1:4]
	fmt.Println("Subset [1:4]:", subset)
	
	// Make with capacity
	moreNumbers := make([]int, 3, 5)
	fmt.Printf("Len: %d, Cap: %d, Values: %v\n", 
		len(moreNumbers), cap(moreNumbers), moreNumbers)
}`,
		},
		{
			ID:          "maps",
			Title:       "Maps",
			Description: "Maps are Go's built-in hash table / dictionary type.",
			Category:    "Collections",
			Code: `package main

import "fmt"

func main() {
	// Create map
	ages := make(map[string]int)
	
	// Add entries
	ages["Alice"] = 30
	ages["Bob"] = 25
	ages["Charlie"] = 35
	
	fmt.Println("Ages:", ages)
	
	// Access value
	fmt.Println("Alice's age:", ages["Alice"])
	
	// Check if key exists
	age, exists := ages["David"]
	if exists {
		fmt.Println("David's age:", age)
	} else {
		fmt.Println("David not found")
	}
	
	// Delete entry
	delete(ages, "Bob")
	fmt.Println("After delete:", ages)
}`,
		},
		{
			ID:          "range",
			Title:       "Range Iteration",
			Description: "Range iterates over elements in arrays, slices, maps, strings, and channels.",
			Category:    "Collections",
			Code: `package main

import "fmt"

func main() {
	// Range over slice
	numbers := []int{10, 20, 30}
	for index, value := range numbers {
		fmt.Printf("Index %d: %d\n", index, value)
	}
	
	// Range over map
	ages := map[string]int{"Alice": 30, "Bob": 25}
	for name, age := range ages {
		fmt.Printf("%s is %d years old\n", name, age)
	}
	
	// Range over string (runes)
	for i, char := range "Go" {
		fmt.Printf("Character %d: %c\n", i, char)
	}
}`,
		},
		{
			ID:          "type-assertions",
			Title:       "Type Assertions",
			Description: "Type assertions access an interface value's underlying concrete value.",
			Category:    "Types",
			Code: `package main

import "fmt"

func describe(i interface{}) {
	// Type assertion
	str, ok := i.(string)
	if ok {
		fmt.Printf("String value: %q\n", str)
		return
	}
	
	// Type switch
	switch v := i.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case float64:
		fmt.Printf("Float: %.2f\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

func main() {
	describe("Hello")
	describe(42)
	describe(3.14)
	describe(true)
}`,
		},
		{
			ID:          "closures",
			Title:       "Closures",
			Description: "Functions can be closures, referencing variables from outside their body.",
			Category:    "Advanced",
			Code: `package main

import "fmt"

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	// Each counter has its own state
	counter1 := counter()
	counter2 := counter()
	
	fmt.Println(counter1()) // 1
	fmt.Println(counter1()) // 2
	fmt.Println(counter2()) // 1
	fmt.Println(counter1()) // 3
	fmt.Println(counter2()) // 2
}`,
		},
		{
			ID:          "context",
			Title:       "Context Package",
			Description: "Context carries deadlines, cancellation signals, and request-scoped values.",
			Category:    "Advanced",
			Code: `package main

import (
	"context"
	"fmt"
	"time"
)

func doWork(ctx context.Context, name string) {
	for i := 1; i <= 5; i++ {
		select {
		case <-ctx.Done():
			fmt.Printf("%s: Cancelled!\n", name)
			return
		case <-time.After(200 * time.Millisecond):
			fmt.Printf("%s: Working... (%d/5)\n", name, i)
		}
	}
	fmt.Printf("%s: Done!\n", name)
}

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(), 
		500*time.Millisecond,
	)
	defer cancel()
	
	go doWork(ctx, "Worker")
	
	time.Sleep(1 * time.Second)
}`,
		},
	}
}



