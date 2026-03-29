package main

import (
    "fmt"
    "reflect"
)

type Greeter interface {
    Greet() string
}

type Person struct {
    Name string
}

func (p Person) Greet() string {
    return "Hello，" + p.Name
}

func main() {
    p1 := Person{Name: "Alice"}
    
    var greeter Greeter
    greeter = p1
    
    value := reflect.ValueOf(greeter)
    fmt.Println("Type of greeter:", value.Type())
    fmt.Println("Value of greeter:", value)  // 可以安全地打印值
    
    // 正确的nil检查方式：
    // 1. 如果是接口类型，可以用IsNil但需要先确保底层值是指针
    // 2. 或者直接比较接口变量本身
    if greeter != nil {
        fmt.Println("Greeter is not nil")
        fmt.Printf("Greeting: %s\n", greeter.Greet())
    }
}