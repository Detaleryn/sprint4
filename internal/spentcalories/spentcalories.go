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
	LenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining принимает строку типа - "3456,Ходьба,3h00m"
// разделяет строку по знаку "," и проверяет длину слайса == 3
// возвращает кол-во шагов, тип и продолжительность активности
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("Неверный формат")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, errors.New("Неверный формат шагов")
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("Нулевое количество шагов")
	}
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, errors.New("Ошибка времени")
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("Нулевое время")
	}
	typeActive := parts[1]
	return steps, typeActive, duration, nil
}

// distance - возвращает дистанцию в километрах
func distance(steps int, height float64) float64 {
	return (height * stepLengthCoefficient * float64(steps)) / mInKm
}

// meanSpeed - определяет среднюю скорость пользователя
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 || height <= 0 {
		return 0
	}
	d := distance(steps, height)
	return d / duration.Hours()
}

// TrainingInfo - возвращает строку типа
/*
Тип тренировки: Бег
Длительность: 0.75 ч.
Дистанция: 10.00 км.
Скорость: 13.34 км/ч
Сожгли калорий: 18621.75 */
// на вход строка типа - "3456,Ходьба,3h00m", вес и рост пользователя
// строка конверт благодаря функции parseTraining, свитч сравнивает значение
// переменной тайпАктив, и высчитывает возвращаемую строку
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeActive, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var message string
	switch typeActive {
	case "Бег":
		spentRunningCalories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		msg := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n",
			fmt.Sprintf("Тип тренировки: %s", typeActive),
			fmt.Sprintf("Длительность: %.2f ч.", duration.Hours()),
			fmt.Sprintf("Дистанция: %.2f км.", distance(steps, height)),
			fmt.Sprintf("Скорость: %.2f км/ч", meanSpeed(steps, height, duration)),
			fmt.Sprintf("Сожгли калорий: %.2f", spentRunningCalories))
		message += msg
	case "Ходьба":
		spentWalkingCalories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		msg := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n",
			fmt.Sprintf("Тип тренировки: %s", typeActive),
			fmt.Sprintf("Длительность: %.2f ч.", duration.Hours()),
			fmt.Sprintf("Дистанция: %.2f км.", distance(steps, height)),
			fmt.Sprintf("Скорость: %.2f км/ч", meanSpeed(steps, height, duration)),
			fmt.Sprintf("Сожгли калорий: %.2f", spentWalkingCalories))
		message += msg
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	return message, nil
}

// RunningSpentCalories - высчитывает количество калорий при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Неверный формат")
	}
	avgSpeed := meanSpeed(steps, height, duration)
	return (weight * avgSpeed * duration.Minutes()) / minInH, nil
}

// WalkingSpentCalories - высчитывает количество калорий при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Неверный формат")
	}
	avgSpeed := meanSpeed(steps, height, duration)
	return ((weight * avgSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil
}
