package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// Деление строки на слайсы строк
	sliceStr := strings.Split(datastring, ",")
	// Проверка наличия двух слайсов
	if len(sliceStr) != 2 {
		return fmt.Errorf("ожидалось 2 элемента, получено %d", len(sliceStr))
	}
	// Преобразование string в int
	steps, err := strconv.Atoi(sliceStr[0])
	// Проверка на ошибку
	if err != nil {
		return err
	}
	// Проверка на кол-во шагов
	if steps <= 0 {
		return fmt.Errorf("некорректное значение шагов %d", steps)
	}
	// Запись шагов в структуру Daystep
	ds.Steps = steps
	// Преобразование string в Duration
	duration, err := time.ParseDuration(sliceStr[1])
	// Проверка на ошибку
	if err != nil {
		return err
	}
	// Проверка длительности активности
	if duration <= 0 {
		return fmt.Errorf("некорректное значение интервала времени %v", duration)
	}
	// Запись длительности в структуру Daystep
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Рассчет дистанции
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	// Формирование сообщения вывода
	msg := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories)
	return msg, nil
}
