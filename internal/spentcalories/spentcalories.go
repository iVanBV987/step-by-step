package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	slice := strings.Split(data, ",")
	if len(slice) != 3 {
		return 0, "", 0, fmt.Errorf("ожидается ровно 3 значения")
	}
	stepsSTR := strings.TrimSpace(slice[0])
	timeSTR := strings.TrimSpace(slice[2])
	activity := strings.TrimSpace(slice[1])
	steps, err := strconv.Atoi(stepsSTR)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка при парсинге шагов")
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}
	duration, err := time.ParseDuration(timeSTR)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка при парсинге даты")
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	dist := stepLength * float64(steps) / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	if duration <= 0 {
		return 0
	}
	averageSpeed := distance(steps, height) / duration.Hours()
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	var distation float64
	var speed float64
	var calories float64
	switch activity {
	case "Бег":
		fmt.Println("тип активности бег")
		distation = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		fmt.Println("тип активности ходьба")
		distation = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		activity, duration.Hours(), distation, speed, calories,
	)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0.0, fmt.Errorf("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0.0, fmt.Errorf("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0.0, fmt.Errorf("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0.0, fmt.Errorf("продолжительность должна быть больше нуля")
	}
	averageSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	spentCalories := (weight * averageSpeed * durationInMinutes) / minInH
	return spentCalories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0.0, fmt.Errorf("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0.0, fmt.Errorf("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0.0, fmt.Errorf("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0.0, fmt.Errorf("продолжительность должна быть больше нуля")
	}
	averageSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	spentCalories := (weight * averageSpeed * durationInMinutes) / minInH
	walkingCalories := spentCalories * walkingCaloriesCoefficient
	return walkingCalories, nil
}
