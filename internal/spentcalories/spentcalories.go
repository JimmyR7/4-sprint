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
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// Разделить строку на слайс строк
	parts := strings.Split(data, ",")

	// Проверить, чтобы длина слайса была равна 3
	if len(parts) != 3 {
		return 0, "", 0, errors.New("неверный формат строки: ожидается формат 'шаги,вид_активности,продолжительность'")
	}

	// Преобразовать первый элемент (количество шагов) в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования шагов: %w", err)
	}

	// Проверить, что количество шагов больше 0
	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше 0")
	}

	// Второй элемент - вид активности, проверяем что он не пустой
	activity := strings.TrimSpace(parts[1])
	if activity == "" {
		return 0, "", 0, errors.New("вид активности не может быть пустым")
	}

	// Преобразовать третий элемент в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга продолжительности: %w", err)
	}

	// Проверить, что продолжительность больше 0
	if duration <= 0 {
		return 0, "", 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	// Проверка на некорректные значения
	if steps <= 0 || height <= 0 {
		return 0
	}

	// Рассчитать длину шага
	stepLen := height * stepLengthCoefficient

	// Умножить количество шагов на длину шага и разделить на метры в км
	return (float64(steps) * stepLen) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверить, что продолжительность больше 0
	if duration <= 0 {
		return 0
	}

	// Вычислить дистанцию
	dist := distance(steps, height)

	// Перевести продолжительность в часы
	hours := duration.Hours()

	// Вычислить среднюю скорость
	return dist / hours
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверить входные параметры
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// Рассчитать среднюю скорость
	speed := meanSpeed(steps, height, duration)

	// Перевести продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Рассчитать калории
	calories := (weight * speed * durationMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверить входные параметры
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// Рассчитать среднюю скорость
	speed := meanSpeed(steps, height, duration)

	// Перевести продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Рассчитать калории
	calories := (weight * speed * durationMinutes) / minInH

	// Применить корректирующий коэффициент
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// Получить значения с помощью parseTraining()
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	// Переменные для результатов
	var activityType string
	var dist, speed, calories float64
	var calErr error

	// Проверить вид тренировки
	switch activity {
	case "Бег", "бег":
		activityType = "Бег"
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, calErr = RunningSpentCalories(steps, weight, height, duration)
		if calErr != nil {
			log.Println(calErr)
			return "", calErr
		}

	case "Ходьба", "ходьба":
		activityType = "Ходьба"
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, calErr = WalkingSpentCalories(steps, weight, height, duration)
		if calErr != nil {
			log.Println(calErr)
			return "", calErr
		}

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
	}

	// Сформировать строку для возврата (добавлен \n в конце)
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activityType, duration.Hours(), dist, speed, calories), nil
}
