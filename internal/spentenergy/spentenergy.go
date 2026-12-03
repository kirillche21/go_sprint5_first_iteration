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
	textOfError := "Ошибка: Вводные данные некорректны"
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("%s", textOfError)
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMin := duration.Minutes()

	caloriesBurned := ((weight * meanSpeed * durationInMin) / float64(minInH)) * walkingCaloriesCoefficient

	return caloriesBurned, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	textOfError := "Ошибка: Вводные данные некорректны"
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("%s", textOfError)
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMin := duration.Minutes()

	caloriesBurned := (weight * meanSpeed * durationInMin) / float64(minInH)

	return caloriesBurned, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	meanSpeed := distance / duration.Hours()

	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	lenOfStep := height * stepLengthCoefficient
	lenOfDistance := float64(steps) * lenOfStep
	distanceInKm := lenOfDistance / mInKm

	return distanceInKm
}
