package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/strategycomplex/go-geocodio"
)

var geoCodio *geocodio.Geocodio

func init() {

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
	}

	apiKey := os.Getenv("GEOCODIO_API_KEY")
	if apiKey == "" {
		fmt.Println("GEOCODIO_API_KEY is not set in the environment variables.")
	}

	geoCodio, err = geocodio.New(apiKey)
	if err != nil {
		fmt.Printf("Error initializing Geocodio client: %v\n", err)
	}

}

func main() {

	result, err := geoCodio.Geocode("42370 Bob Hope Dr, Rancho Mirage, CA")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Geocode Result %v", result)

	resultReverse, err := geoCodio.Reverse(38.9002898, -76.9990361)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Reverse Geocode Result %v", resultReverse)
}
