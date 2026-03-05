package main

import (
	"demosearch/internal"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load() 
	internal.RunServer()
}
