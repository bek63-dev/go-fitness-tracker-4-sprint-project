package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // Количество метров в километре.
	minInH                     = 60   // Количество минут в часе.
	stepLengthCoefficient      = 0.45 // Коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // Коэффициент для расчета калорий при ходьбе
)

var (
	ErrInvalidDataLength   = errors.New("invalid data length")
	ErrNonPositiveValue    = errors.New("non-positive value")
	ErrUnknownTrainingType = errors.New("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")

	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("len(parts) = %d: expected 3: %w", len(parts), ErrInvalidDataLength)
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("parse steps: %w", err)
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("steps = %d: expected > 0: %w", steps, ErrNonPositiveValue)
	}

	trainingType := parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("parse duration: %w", err)
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("duration = %s: expected > 0: %w", duration, ErrNonPositiveValue)
	}

	return steps, trainingType, duration, nil
}

func distance(steps int, height float64) float64 {
	return ((height * stepLengthCoefficient) * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	switch {
	case steps <= 0:
		return 0, fmt.Errorf("steps = %d: expected > 0: %w", steps, ErrNonPositiveValue)
	case weight <= 0:
		return 0, fmt.Errorf("steps = %.2f: expected > 0: %w", weight, ErrNonPositiveValue)
	case height <= 0:
		return 0, fmt.Errorf("steps = %.2f: expected > 0: %w", height, ErrNonPositiveValue)
	case duration <= 0:
		return 0, fmt.Errorf("duration = %s: expected > 0: %w", duration, ErrNonPositiveValue)
	}
	spentCalories := (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH
	return spentCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	spentCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return spentCalories * walkingCaloriesCoefficient, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	formatOutput := func(trainingType string, duration time.Duration, steps int, height, spentCalories float64) string {
		return fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingType, duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), spentCalories)
	}

	var spentCalories float64

	switch trainingType {
	case "Бег":
		spentCalories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		spentCalories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", ErrUnknownTrainingType
	}

	if err != nil {
		log.Println(err)
		return "", err
	}

	return formatOutput(trainingType, duration, steps, height, spentCalories), nil
}
