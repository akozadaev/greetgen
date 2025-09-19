package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/akozadaev/greetgen/greet"
)

func main() {
	name := flag.String("name", "World", "Имя для приветствия")
	lang := flag.String("lang", "en", "Язык: en, ru, es")
	flag.Parse()

	service := greet.NewGreetingService(*lang)
	greeting := service.Hello(*name)
	fmt.Println(greeting)
}
