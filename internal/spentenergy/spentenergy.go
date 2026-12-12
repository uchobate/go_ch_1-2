package spentenergy

import (
	"time"
	"errors"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем, что шагов не меньше 0, если меньше указываем ошибку
	if steps <= 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	// провека веса пользователя, он должен быть больше 0, либо возвращаем ошибку
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	// провека роста пользователя, он должен быть больше 0, либо возвращаем ошибку
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	// Проверяем, что продолжительность бега положительная, либо возвращаем ошибку
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}
	// Вычисляем среднюю скорость с помощью функции MeanSpeed
	meanSpeed := MeanSpeed(steps, height, duration)
	// Переводим продолжительность в минуты
	duration_Min := duration.Minutes()
	// Считаем калории 
	callories := (weight * meanSpeed * duration_Min) / minInH
	// Умножаем на корректирующий коэффициент для ходьбы
	callories = callories * walkingCaloriesCoefficient
	// Возвращаем рассчитанное количество калорий и nil вместо ошибки
	return callories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем, что шагов не меньше 0, если меньше указываем ошибку
	if steps <= 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	// провека веса пользователя, он должен быть больше 0, либо возвращаем ошибку
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	// провека роста пользователя, он должен быть больше 0, либо возвращаем ошибку
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	// Проверяем, что продолжительность бега положительная, либо возвращаем ошибку
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}
	// Вычисляем среднюю скорость с помощью функции MeanSpeed
	meanSpeed := MeanSpeed(steps, height, duration)
	// Переводим продолжительность в минуты
	duration_Min := duration.Minutes()
	// Считаем калории 
	callories := (weight * meanSpeed * duration_Min) / minInH
	// Возвращаем рассчитанное количество калорий и nil вместо ошибки
	return callories, nil
} 

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// проверка на отрицательное значение
	if steps <= 0 {
		return 0
	}
	// Проверка на продолжительность
	if duration <= 0 {
		return 0
	}
	//Считаем пройденную дистанцию
	distance := Distance(steps, height)
	//переводим время в часы
	hours := duration.Hours()
	//считаем скорость
	speed := distance / hours
	//возвращаем скорость
	return speed
}

func Distance(steps int, height float64) float64 {
	// считаем длину шага в метрах
	step_L := height * stepLengthCoefficient
	// считаем общее расстояние в метрах
	distance_M := float64(steps) * step_L
	// приводим дистанцию из метро в километры
	distance_KM := distance_M / mInKm
	// возвращаем дистанцию
	return distance_KM
}