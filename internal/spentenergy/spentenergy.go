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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("steps must be > 0")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be > 0")
	}
	if height <= 0 {
		return 0, errors.New("height must be > 0")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be > 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration) // km/h
	minutes := duration.Minutes()                   // to minutes
	calories := (weight * meanSpeed * minutes) / float64(minInH)
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("steps must be > 0")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be > 0")
	}
	if height <= 0 {
		return 0, errors.New("height must be > 0")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be > 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration) // km/h
	minutes := duration.Minutes()                   // to minutes
	calories := (weight * meanSpeed * minutes) / float64(minInH)

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 || duration <= 0 {
		return 0
	}
	distKm := Distance(steps, height)
	hours := duration.Hours() // to hours
	return distKm / hours
}

func Distance(steps int, height float64) float64 {
	// steps in meters
	stepLen := height * stepLengthCoefficient
	// walked (м)
	meters := float64(steps) * stepLen
	// to km
	return meters / float64(mInKm)
}
