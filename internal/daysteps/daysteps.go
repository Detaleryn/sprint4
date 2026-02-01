package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

// Доброй ночи)
const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage конвертирует строку типа "кол-во шагов, продолжит-сть"
// в тип инт количество шагов и в тайм продолжительность
// при конвертировании проверка длины слайса == 2
func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("неверный формат")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, errors.New("ошибка преобразования шагов")
	}
	if steps <= 0 {
		return 0, 0, errors.New("нулевое количество шагов")
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, errors.New("ошибка времени")
	}
	if duration <= 0 {
		return 0, 0, errors.New("нулевое время")
	}
	return steps, duration, nil
}

// DayActionInfo возвращает строку типа -
// Количество шагов: 792.
// Дистанция составила 0.51 км.
// Вы сожгли 221.33 ккал.
// использует функцию parsePackage
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 || duration <= 0 {
		return ""
	}
	distance := (float64(steps) * stepLength) / mInKm

	a, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	msg := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, a)
	return msg
}
