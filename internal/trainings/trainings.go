package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// Деление строки на слайсы строк
	sliceStr := strings.Split(datastring, ",")
	// Проверка наличия трех слайсов
	if len(sliceStr) != 3 {
		return fmt.Errorf("ожидалось 3 элемента, получено %d", len(sliceStr))
	}
	// Преобразование string в int
	steps, err := strconv.Atoi(sliceStr[0])
	// Проверка на ошибку
	if err != nil {
		return err
	}
	// Проверка на кол-во шагов
	if steps <= 0 {
		return fmt.Errorf("некорректное значение кол-ва шагов %d", steps)
	}
	// Запись шагов в структуру Training
	t.Steps = steps
	// Преобразование string в duration
	duration, err := time.ParseDuration(sliceStr[2])
	// Проверка на ошибку
	if err != nil {
		return err
	}
	// Запись активности в структуру Training
	t.TrainingType = sliceStr[1]
	// Проверка длительности активности
	if duration <= 0 {
		return fmt.Errorf("некорректное значение времени %v", duration)
	}
	// Запись длительности активности в структуру Training
	t.Duration = duration
	// Возврат ошибки в случае ее отсутствия
	return nil

}

func (t Training) ActionInfo() (string, error) {
	// Вычисление дистанции
	distance := spentenergy.Distance(t.Steps, t.Height)
	// Вычисление средней скорости
	meanspeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	// Проверка типа тренировки
	if t.TrainingType != "Бег" && t.TrainingType != "Ходьба" {
		return "", errors.New("неизвестный тип тренировки")
	}
	//Рассчет каллорий в зависимости от типа тренировки
	msg := ""
	switch t.TrainingType {
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		// Создание сообщения для вывода
		msg = fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanspeed, calories)
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		// Создание сообщения для вывода
		msg = fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanspeed, calories)
	}
	return msg, nil
}
