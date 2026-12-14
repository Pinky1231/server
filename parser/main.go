package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Data struct {
	Timestamp time.Time `json:"timestamp"`
	Price     float64   `json:"price"`
}

var filePath = "C:/Users/Pinky/Documents/go_assets/parser/test_data.json"

func main() {
	// data_enc()

	data, err := data_decode(filePath)
	if err != nil {
		fmt.Println("ошибка в исполнении data_decode!")
		return
	}
	fmt.Println(data)

}

func data_enc() {

	data := []Data{}

	for i := range 60 {
		data = append(data,
			Data{
				Timestamp: time.Now(),
				Price:     100 * float64(i),
			},
		)
		// time.Sleep(time.Second)
	}

	jsonData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		fmt.Println("ошибка формирования json!")
		return
	}

	fmt.Println(string(jsonData))

	err = os.WriteFile(filePath, jsonData, 0644)
	if err != nil {
		fmt.Println("ошибка записи файла!")
		return
	}
}

func data_decode(filePath string) ([]Data, error) {

	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("Ошибка четния! %w", err)
	}
	var data []Data

	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		fmt.Printf("ошибка ")
		return nil, fmt.Errorf("Ошибка декодировани! %w", err)
	}

	return data, nil
}
