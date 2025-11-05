package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	for _, char := range data {
		if unicode.IsSpace(char) {
			return 0, 0, fmt.Errorf("ошибка при парсинге строки")
		}
	}
	slice := strings.Split(data, ",")
	if len(slice) != 2 {
		return 0, 0, fmt.Errorf("ожидается ровно 2 значения")
	}
	stepsSTR := strings.TrimSpace(slice[0])
	timeSTR := strings.TrimSpace(slice[1])

	steps, err := strconv.Atoi(stepsSTR)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка при парсинге шагов")
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}
	duration, err := time.ParseDuration(timeSTR)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка при парсинге даты")
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ("")
	}

	distance := float64(steps) * stepLength
	distanceInKm := distance / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println("Ошибка при расчёте калорий:", err)
		return ""
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceInKm, calories)
	return result
}
