package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// КОЛИЧЕСТВО КАЛОРИЙ ПРИ ХОДЬБЕ
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("invalid format")
	}

	if weight <= 0 {
		return 0, errors.New("invalid format")
	}

	if height <= 0 {
		return 0, errors.New("invalid format")
	}

	if duration <= 0 {
		return 0, errors.New("invalid format")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()

	countCalories := ((weight * meanSpeed * durationMinutes) / minInH) * walkingCaloriesCoefficient

	return countCalories, nil
}

// КОЛИЧЕСТВО КАЛОРИЙ ПРИ БЕГЕ
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("invalid format")
	}

	if weight <= 0 {
		return 0, errors.New("invalid format")
	}

	if height <= 0 {
		return 0, errors.New("invalid format")
	}

	if duration <= 0 {
		return 0, errors.New("invalid format")
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()

	countCalories := (weight * meanSpeed * durationMinutes) / minInH

	return countCalories, nil
}

// СРЕДНЯЯ СКОРОСТЬ
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}

	if steps <= 0 {
		return 0
	}

	distanceKm := Distance(steps, height)

	durationHours := duration.Hours()

	meanSpeed := distanceKm / durationHours

	return meanSpeed
}

// ДИСТАНЦИЯ В КМ
func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	lenSteps := height * stepLengthCoefficient

	distanceKm := (float64(steps) * lenSteps) / mInKm

	return distanceKm
}
