package main

import (
    "fmt"
    "reflect"
)

type Animal interface {
    Speak() string
}

type Dog struct{}
func (d Dog) Speak() string { return "汪汪" }

type Cat struct{}
func (c Cat) Speak() string { return "喵喵" }

func printTypeInfo(a Animal) {
    // 1. 类型断言
    if dog, ok := a.(Dog); ok {
        fmt.Println("断言为 Dog:", dog.Speak())
    }
    if cat, ok := a.(Cat); ok {
        fmt.Println("断言为 Cat:", cat.Speak())
    }

    // 2. 类型开关
    switch v := a.(type) {
    case Dog:
        fmt.Println("类型开关: Dog, 叫声:", v.Speak())
    case Cat:
        fmt.Println("类型开关: Cat, 叫声:", v.Speak())
    default:
        fmt.Println("未知动物")
    }

    // 3. 反射
    t := reflect.TypeOf(a)
    fmt.Printf("反射: 类型=%v, 种类=%v\n", t, t.Kind())
}

func main() {
    var a Animal = Dog{}
    printTypeInfo(a)
}