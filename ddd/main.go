package main

import (
    "fmt"
    "sync"
)

func main() {

    ch1 := make(chan struct{})
    ch2 := make(chan struct{})

    var wg sync.WaitGroup

    wg.Add(1)
    go func() {
        defer wg.Done()
        var a = []rune{'a', 'b', 'c','d'}
        for _,c := range a {
            <- ch1
            fmt.Printf("%c", c)
            ch2 <- struct{}{}
        }
    }()

    wg.Add(1)
    go func() {
        defer wg.Done()
        var b = []rune{'1', '2', '3', '4'}
        for _,c := range b {
            <- ch2
            fmt.Printf("%c", c)
            ch1 <- struct{}{}
        }
    }()

    ch1 <- struct{}{}

    wg.Wait()
    close(ch1)
    close(ch2)
}