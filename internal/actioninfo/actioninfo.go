package actioninfo

import (
	"log"
)

type DataParser interface {
	// Parse разбирает строку с данными и заполняет поля структуры
	Parse(datastring string) error
	// ActionInfo формирует и возвращает строку с информацией об активности
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// Перебираем все строки с данными об активностях.
	for _, line := range dataset {
		// Парсим текущую строку в структуру (Training или DaySteps)
		err := dp.Parse(line)
		// Если при парсинге произошла ошибка - логируем её и продолжаем работать
		if err != nil {
			log.Printf("ошибка парсинга строки %q: %v", line, err)
			continue
		}
		// Формируем строку с информацией об активности 
		info, err := dp.ActionInfo()
		// Если при формировании информации произошла ошибка - логируем её
		if err != nil {
			log.Printf("ошибка формирования информации: %v", err)
			continue
		}
		// Выводим получившуюся строку в консоль
		log.Println(info)
	}
}
