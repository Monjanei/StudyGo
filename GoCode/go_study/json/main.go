package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Car struct {
	Model string `json:"车商"`
	Year  int
	Color []string
}

func main() {
	cars := []Car{
		{Model: "小米su7", Year: 2, Color: []string{"blue", "yellow", "red"}}, {Model: "bench", Year: 2, Color: []string{"blue", "yellow"}}, {Model: "wenjie", Year: 1, Color: []string{"black", "wriht"}},
	}
	for _, car := range cars {
		fmt.Println(car)
	}
	data, err := json.Marshal(cars)
	if err != nil {
		log.Fatalf("JSON marshaling failed: %s", err)
	}
	fmt.Printf("%s\n", data)
	data1, err := json.MarshalIndent(cars, "", "  ")
	if err != nil {
		log.Fatalf("JSON marshaling failed: %s", err)
	}
	fmt.Printf("%s\n", data1)
}
