package daysteps

import (
	"time"
	"errors"
	"strconv"
	"strings"
	"fmt"
	
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// Количество шагов за прогулку.
	Steps int
	// Длительность прогулки.
	Duration time.Duration
	// Персональные данные пользователя из personaldata
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// Разбиваем вхоящую строку по запятой на слайс строк
	parts := strings.Split(datastring, ",")
	// Проверяем, что слайс состоит ровно из 2 элементов
	if len(parts) != 2 {
		return errors.New("неверный формат строки: ожидается 2 элемента")
	}
	// Преобразуем первую часть в числовой формать при ошибке возвращаем ошибку
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	// Проверяем, что количество шагов положительное
	if steps <= 0 {
        return errors.New("количество шагов должно быть больше нуля")
    }
	// Сохраняем количество шагов в поле структуры
	ds.Steps = steps
	// Преобразуем вторую часть из строки в time.Duration либо возвращаем ошибку
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}
	// Ghjdthztv xnj lkbntkmyjcnm ,jkmit 0
	if duration <= 0 {
		return errors.New("продолжительность должна быть больше нуля")
	}
	// Сохраняем длительность в поле структуры
	ds.Duration = duration
	// Если ошибок нет - возвращаем nil
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Вычисляем дистанцию в километрах через функцию из spentenergy
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Вычисляем сожжённые калории при ходьбе при помощи WalkingSpentCalories
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	// Если функция вернула ошибку - возвращаем пустую строку и эту ошибку
	if err != nil {
		return "", err
	}

	// Формируем итоговую строку с данными о прогулке.
	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,   // количество шагов
		distance,   // дистанция в км
		calories,   // сожжённые калории
	)
	// Возвращаем сформированную строку и nil вместо ошибки.
	return result, nil
}
