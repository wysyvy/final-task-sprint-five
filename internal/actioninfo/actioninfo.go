package actioninfo

import "fmt"

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, value := range dataset {
		err := dp.Parse(value)
		if err != nil {
			continue
		}

		res, err := dp.ActionInfo()
		if err != nil {
			continue
		}

		fmt.Println(res)
	}
}
