package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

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
	slice := strings.Split(data, ",")
	if len(slice) != 2 {
		panic("ожидается ровно два значения")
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
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.", steps, distanceInKm, calories)
	return result
}
