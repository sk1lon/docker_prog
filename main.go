package main

import (
	hpserver "docker/hp_server"
	"fmt"
)

func main() {
	fmt.Println("ZAPUSK")
	err := hpserver.StartServer()
	if err != nil {
		fmt.Println("oshibka", err)
	} else {
		fmt.Println("USPEX")
	}
}
