package trainings

import (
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
	splittedData := strings.Split(datastring, ",")
	if len(splittedData) != 3 {
		return fmt.Errorf("Ошибка: Длина слайса %d != 3", len(splittedData))
	}

	valueOfSteps, err := strconv.Atoi(splittedData[0])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования 1-го элемента: %v", err)
	}
	if valueOfSteps <= 0 {
		return fmt.Errorf("Ошибка: количество шагов < 0 %v", err)
	}
	t.Steps = valueOfSteps

	typeOfActivity := splittedData[1]
	t.TrainingType = typeOfActivity

	durationOfWalk, err := time.ParseDuration(splittedData[2])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования 3-го элемента: %v", err)
	}
	if durationOfWalk <= 0 {
		return fmt.Errorf("Ошибка: длительность прогулки < 0 %d", durationOfWalk)
	}
	t.Duration = durationOfWalk

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var calories float64

	if t.TrainingType == "Бег" {
		calories, _ = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	} else if t.TrainingType == "Ходьба" {
		calories, _ = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	} else {
		return "", fmt.Errorf("Ошибка: неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
}
