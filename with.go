package main

import (
	"fmt"
)

func wjth() {
	chanal1 := make(chan int)
	chanal2 := make(chan int)
	go func() {
		chanal1 <- 10
		close(chanal1)
	}()
	go func() {
		chanal2 <- 40
		close(chanal2)
	}()
	closedChannnel1, closedChannnel2 := false, false
	for {
		if closedChannnel1 && closedChannnel2 {
			break
		}
		select {
		case v, ok := <-chanal1:
			if !ok {
				closedChannnel1 = true
				continue
			}
			fmt.Println("channel1:", v)
		case v, ok := <-chanal2:
			if !ok {
				closedChannnel2 = true
				continue
			}
			fmt.Println("channel2:", v)
		}
	}

}
