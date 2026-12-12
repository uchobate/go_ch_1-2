package trainings

import (
	"time"
	"errors"
	"strconv"
	"strings"
	"fmt"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)


type Training struct {
	// Steps хранит количество шагов, проделанных за тренировку
	Steps int
	// TrainingType хранит тип тренировки
	TrainingType string
	// Duration хранит длительность тренировки
	Duration time.Duration
	// Встраиваем данные из personaldata.Personal 
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// Разбиваем вхоящую строку по запятой на слайс строк
	parts := strings.Split(datastring, ",")
	// Проверяем, что слайс состоит ровно из 3 элементов
	if len(parts) != 3 {
		return errors.New("неверный формат строки: ожидается 3 элемента")
	}
	// Преобразуем первый элемент из строки в int
	steps, err := strconv.Atoi(parts[0])
	// При несоответствии формата возвращаем
	if err != nil {
		return err
	}
	// Проверяем, что количество шагов положительное
	if steps <= 0 {
        return errors.New("количество шагов должно быть больше нуля")
    }
	// Сохраняем полученное число шагов в поле структуры
	t.Steps = steps
	// Второй элемент - тип тренировки
	t.TrainingType = parts[1]
	// Преобразуем третий элемент из строки в time.Duration, возвращаем длительность или ошибку.
	duration, err := time.ParseDuration(parts[2])
	// Если формат длительности неверный -- возвращаем ошибку
	if err != nil {
		return err
	}
	//Проверяем продолжительность должна быть больше 0
	if duration <= 0 {
		return errors.New("продолжительность должна быть больше нуля")
	}
	// Сохраняем полученную длительность в поле структуры.
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// Вычисляем дистанцию в километрах, используя функцию из пакета spentenergy.
	distance := spentenergy.Distance(t.Steps, t.Height)
	// Вычисляем среднюю скорость в км/ч через функцию MeanSpeed из пакета spentenergy.
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	// Объявляем переменную для хранения сожжённых калорий.
	var callories float64
	// Объявляем переменную для ошибки, которую может вернуть функция расчёта калорий.
	var err error
	// В зависимости от типа тренировки вызываем соответствующую функцию расчёта калорий.
	switch t.TrainingType {
	case "Бег":
		// Для бега используем RunningSpentCalories
		callories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		// Для ходьбы используем WalkingSpentCalories
		callories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		// Если тип тренировки неизвестен - возвращаем пустую строку и ошибку
		return "", errors.New("неизвестный тип тренировки")
	}
	// Если функция расчёта калорий вернула ошибку - пишем её в  переменную err
	if err != nil {
		return "", err
	}
	// Формируем итоговую строку с данными о тренировке.
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,     // тип тренировки
		t.Duration.Hours(), // длительность в часах
		distance,           // дистанция в км
		speed,              // средняя скорость
		callories,           // сожжённые калории
	)
	// Возвращаем сформированную строку и nil в качестве ошибки.
	return result, nil
}
