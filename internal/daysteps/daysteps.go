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

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию

	// Делим строку на две части по запятой
	txt := strings.Split(data, ",")

	if len(txt) != 2 {
		err := errors.New("Ошибка данных, не соответсвует формату. Парсинг дневной активности")
		return 0, 0, err
	}

	//Преобразовываем количество шагов в int
	stps, err := strconv.Atoi(txt[0])
	if err != nil {
		err := errors.New("Ошибка конвертации количества шагов. Дневная активность")
		return 0, 0, err
	}
	if stps <= 0 {
		err := errors.New("Количество шагов не может иметь отрицательное значение или быть равным 0. Дневная активность")
		return 0, 0, err
	}
	// Парсинг времени

	tim, err := time.ParseDuration(txt[1])

	if err != nil {
		err := errors.New("Ошибка парсинга времени. Дневная активность")
		return 0, 0, err
	}

	if tim <= 0 {
		err := errors.New("Время не может иметь отрицательное значение или быть равным 0. Дневная активность")
		return 0, 0, err
	}

	return stps, tim, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	stp, tim, err := parsePackage(data)

	if err != nil {
		err := errors.New("Ошибка данных дневной активности")
		log.Println(err)
		return ""
	}

	if stp <= 0 {
		err := errors.New("Количество шагов не может быть равно 0 или иметь отрицательное значение. Дневная активность")
		log.Println(err)
		return ""
	}

	if tim <= 0 {
		err := errors.New("Время не может быть равным 0 или иметь отрицальеное значение. Дневная активность")
		log.Println(err)
		return ""
	}

	// Вычисляем дистанцию в км

	dist := (float64(stp) * stepLength) / mInKm

	// Считаем калории при ходьбе

	spentCalories, err := spentcalories.WalkingSpentCalories(stp, weight, height, tim)
	if err != nil {
		err := errors.New("Ошибка расчета калорий дневной активности")
		return fmt.Sprintf("%s", err)
	}

	if tim <= 0 {
		err := errors.New("Время не может быть равным 0 или иметь отрицальеное значение. Дневная активность")
		return fmt.Sprintf("%s", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", stp, dist, spentCalories)
}
