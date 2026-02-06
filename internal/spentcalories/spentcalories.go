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
	// TODO: реализовать функцию

	// Делим строку на две части по запятой
	pTrain := strings.Split(data, ",")

	if len(pTrain) != 3 {
		err := errors.New("Ошибка данных, не соответсвует формату. Парсинг данных тренировки")
		return 0, "", 0, err
	}

	//Преобразовываем количество шагов в int
	stps, err := strconv.Atoi(pTrain[0])
	if err != nil {
		err := errors.New("Ошибка конвертации количества шагов. Тренировка")
		return 0, "", 0, err
	}
	if stps <= 0 {
		err := errors.New("Количество шагов не может быть равно 0 или иметь отрицательное значение. Тренировка")
		return 0, "", 0, err
	}

	// Парсинг времени
	tim, err := time.ParseDuration(pTrain[2])

	if err != nil {
		err := errors.New("Ошибка парсинга времени. Тренировка")
		return 0, "", 0, err
	}

	if tim <= 0 {
		err := errors.New("Время не может быть равным 0 или иметь отрицальеное значение. Тренировка")
		return 0, "", 0, err
	}

	str := fmt.Sprintf("%s", pTrain[1])

	return stps, str, tim, nil

}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}
	stepLengt := height * stepLengthCoefficient
	distKm := (float64(steps) * stepLengt) / mInKm
	return distKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	meanSp := dist / duration.Hours()
	return meanSp
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	stps, typ, tim, err := parseTraining(data)

	if err != nil {
		err := errors.New("Ошибка парсинга данных тренировки")
		log.Println(err)
		return "", err
	}
	if stps <= 0 {
		err := errors.New("Количество шагов не может быть равно 0 или иметь отрицательное значение. Тренировка")
		log.Println(err)
		return "", err
	}
	if tim <= 0 {
		err := errors.New("Время не может быть равным 0 или иметь отрицальеное значение. Тренировка")
		log.Println(err)
		return "", err
	}

	var calories float64
	var calErr error

	switch typ {
	case "Бег":
		calories, calErr = RunningSpentCalories(stps, weight, height, tim)
	case "Ходьба":
		calories, calErr = WalkingSpentCalories(stps, weight, height, tim)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", typ)
	}

	if calErr != nil {
		log.Printf("Ошибка расчета калорий для %s: %v", typ, calErr)
		return "", calErr
	}

	dist := distance(stps, height)
	speed := meanSpeed(stps, height, tim)

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typ, tim.Hours(), dist, speed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		err := errors.New("Количество шагов не может быть равно 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	if weight <= 0 {
		err := errors.New("Вес не может быть равен 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	if height <= 0 {
		err := errors.New("Рост не может быть равен 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	if duration <= 0 {
		err := errors.New("Время не может быть равно 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	meanSp := meanSpeed(steps, height, duration)

	runSpentCalor := (weight * meanSp * duration.Minutes()) / minInH
	if runSpentCalor <= 0 {
		err := errors.New("Ошибка расчета калорий. Бег. Тренировка")
		return 0, err
	} else {
		return runSpentCalor, nil
	}

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		err := errors.New("Количество шагов не может быть равно 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	if weight <= 0 {
		err := errors.New("Вес не может быть равен 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	if height <= 0 {
		err := errors.New("Рост не может быть равен 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	if duration <= 0 {
		err := errors.New("Время не может быть равно 0 или иметь отрицательное значение. Тренировка")
		return 0, err
	}
	meanSp := meanSpeed(steps, height, duration)

	walkSpentCalor := ((weight * meanSp * duration.Minutes()) / minInH) * walkingCaloriesCoefficient
	if walkSpentCalor <= 0 {
		err := errors.New("Ошибка расчета калорий. Шаг. Тренировка")
		return 0, err
	} else {
		return walkSpentCalor, nil
	}
}
