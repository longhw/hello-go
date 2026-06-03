package main

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person     Person // 嵌套Person结构体
	EmployeeID string
}

type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

func (c *SafeCounter) getValue() int {
	return c.count
}

func (e Employee) printInfo() {
	fmt.Printf("Employee ID: %s, Name: %s, Age: %d\n", e.EmployeeID, e.Person.Name, e.Person.Age)
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func main() {
	// num := 12345
	// str := strconv.Itoa(num)
	// fmt.Print(str)
	// loopSelectDemo()

	// x := 5
	// pointerDemo(&x)
	// fmt.Println("x:", x)

	// slice := []int{1, 2, 3, 4, 5}
	// intSlicePointerDemo(&slice)
	// fmt.Println("slice:", slice)

	// goroutinesDemo()
	// time.Sleep(1 * time.Second) // 等待协程完成

	// taskSchedulerDemo()

	// rect := Rectangle{Width: 3, Height: 4}
	// circle := Circle{Radius: 5}
	// fmt.Printf("Rectangle - Area: %.2f, Perimeter: %.2f\n", rect.Area(), rect.Perimeter())
	// fmt.Printf("Circle - Area: %.2f, Perimeter: %.2f\n", circle.Area(), circle.Perimeter())

	// employee := Employee{
	// 	Person:     Person{Name: "Alice", Age: 30},
	// 	EmployeeID: "E12345",
	// }
	// employee.printInfo()

	// channelCommunicationDemo()

	// bufferedChannelDemo()

	SafeCounterDemo()
}

func loopSelectDemo() {
	fmt.Println("=== 循环Select示例 ===")

	ch1 := make(chan int)
	ch2 := make(chan string)

	go func() {
		for i := 0; i < 5; i++ {
			ch1 <- i
			time.Sleep(100 * time.Millisecond)
		}
		close(ch1)
	}()

	go func() {
		for i := 0; i < 3; i++ {
			ch2 <- fmt.Sprintf("msg-%d", i)
			time.Sleep(150 * time.Millisecond)
		}
		close(ch2)
	}()

	for ch1 != nil || ch2 != nil {
		select {
		case val, ok := <-ch1:
			if !ok {
				ch1 = nil
				continue
			}
			fmt.Println("ch1:", val)
		case msg, ok := <-ch2:
			if !ok {
				ch2 = nil
				continue
			}
			fmt.Println("ch2:", msg)
		default:
			fmt.Println("default")
			time.Sleep(50 * time.Millisecond)
		}
	}

	fmt.Println("所有channel已关闭\n")
}

// 题目 ：编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加10，然后在主函数中调用该函数并输出修改后的值。
func pointerDemo(i *int) {
	*i = *i + 10
}

// 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
func intSlicePointerDemo(s *[]int) {
	for i := range *s {
		(*s)[i] = (*s)[i] * 2
	}
}

// 题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
func goroutinesDemo() {
	go func() {
		for i := 1; i <= 10; i++ {
			if i%2 != 0 {
				fmt.Println("Odd:", i)
			}
		}
	}()

	go func() {
		for i := 2; i <= 10; i++ {
			if i%2 == 0 {
				fmt.Println("Even:", i)
			}
		}
	}()
}

// 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
func taskSchedulerDemo() {
	// 定义任务列表
	tasks := []func(){
		func() { time.Sleep(100 * time.Millisecond) },
		func() { time.Sleep(200 * time.Millisecond) },
		func() { time.Sleep(300 * time.Millisecond) },
	}

	taskNames := []string{"Task 1", "Task 2", "Task 3"}

	var wg sync.WaitGroup

	// 启动每个任务的协程
	for i, task := range tasks {
		wg.Add(1)
		go func(task func(), name string) {
			defer wg.Done()
			start := time.Now()
			task() // 执行任务
			fmt.Printf("%s 耗时：%v\n", name, time.Since(start))
		}(task, taskNames[i])
	}

	wg.Wait()
	fmt.Println("所有任务完成")
}

// 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
func channelCommunicationDemo() {
	channel := make(chan int)

	go func() {
		for i := 1; i <= 10; i++ {
			channel <- i // 发送整数到通道
		}
	}()

	go func() {
		for i := 1; i <= 10; i++ {
			val := <-channel // 从通道接收整数
			fmt.Println("接收到的值:", val)
		}
	}()

	time.Sleep(1 * time.Second) // 等待协程完成
}

// 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
func bufferedChannelDemo() {
	channel := make(chan int, 100) // 创建一个缓冲为100的通道

	go func() {
		for i := 1; i <= 100; i++ {
			channel <- i // 发送整数到通道
		}
		close(channel) // 关闭通道
	}()

	go func() {
		for val := range channel { // 从通道接收整数
			fmt.Println("接收到的值:", val)
		}
	}()

	time.Sleep(1 * time.Second) // 等待协程完成
}

// 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
func SafeCounterDemo() {
	counter := &SafeCounter{}

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			for range 1000 {
				counter.Inc()
			}
		})
	}

	wg.Wait()
	fmt.Println("最终计数值:", counter.getValue())
}

func AtomicSafeCounterDemo() {
	var counter int64 = 0

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			for range 1000 {
				atomic.AddInt64(&counter, 1)
			}
		})
	}

	wg.Wait()
	fmt.Println("最终计数值:", counter)
}
