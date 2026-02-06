package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка параметра вес
	if weight <= 0 {
		return 0, fmt.Errorf("некорректное значение %.2f", weight)
	}
	// Проверка параметра рост
	if height <= 0 {
		return 0, fmt.Errorf("некорректное значение %.2f", height)
	}
	// Проверка параметра время
	if duration <= 0 {
		return 0, fmt.Errorf("некорректное значение %v", duration)
	}
	// Проверка кол-во шагов
	if steps <= 0 {
		return 0, fmt.Errorf("некорректное значение %d", steps)
	}
	// Рассчет средней скорости
	meanSpeed := MeanSpeed(steps, height, duration)
	// Рассчет калорий
	calories := ((weight * meanSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка параметра вес
	if weight <= 0 {
		return 0, fmt.Errorf("некорректное значение %.2f", weight)
	}
	// Проверка параметра рост
	if height <= 0 {
		return 0, fmt.Errorf("некорректное значение %.2f", height)
	}
	// Проверка продолжительности активности
	if duration <= 0 {
		return 0, fmt.Errorf("некорректное значение %v", duration)
	}
	// Проверка кол-ва шагов
	if steps <= 0 {
		return 0, fmt.Errorf("некорректное значение %d", steps)
	}
	// Рассчет средней скорости
	meanSpeed := MeanSpeed(steps, height, duration)
	// Рассчет калорий
	calories := (weight * meanSpeed * duration.Minutes()) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверка длительности активности
	if duration <= 0 {
		return 0
	}
	// Вычисление дистанции
	distance := Distance(steps, height)
	// Вычисление средней скорости
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	distance := 0.0
	if height > 0 {
		// Расчет дистанции c известным ростом
		distance = (height * stepLengthCoefficient) * float64(steps) / mInKm
	}
	return distance
}
