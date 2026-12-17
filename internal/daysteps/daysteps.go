package daysteps

import (
	"errors"
	"fmt"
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
	splitDate := strings.Split(data, ",")
	if len(splitDate) != 2 {
		return 0, 0, errors.New("данные указаны некорректно!")
	}
	steps, err := strconv.Atoi(splitDate[0])
	if err != nil {
		return 0, 0, errors.New("неккоректное число шагов!")
	}
	if steps <= 0 {
		return 0, 0, errors.New("число шагов не может быть меньше 0!")
	}

	duration, err := time.ParseDuration(splitDate[1])
	if err != nil {
		return 0, 0, errors.New("неккоректное время!")
	}
	if duration <= 0 {
		return 0, 0, errors.New("время не может быть меньше 0!")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distance := float64(steps) * stepLength / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
