package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		if err := dp.Parse(v); err != nil {
			log.Printf("Ошибка: %v", err)
			continue
		}

		if result, err := dp.ActionInfo(); err != nil {
			log.Printf("Ошибка: %v", err)
		} else {
			fmt.Println(result)
		}
	}
}
