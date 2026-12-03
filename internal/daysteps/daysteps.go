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
	splittedData := strings.Split(datastring, ",")
	if len(splittedData) != 2 {
		return fmt.Errorf("Ошибка: Длина слайса %d != 2", len(splittedData))
	}

	valueOfSteps, err := strconv.Atoi(splittedData[0])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования 1-го элемента: %v", err)
	}
	if valueOfSteps <= 0 {
		return fmt.Errorf("Ошибка: количество шагов < 0 %v", err)
	}
	ds.Steps = valueOfSteps

	durationOfWalk, err := time.ParseDuration(splittedData[1])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования 2-го элемента: %v", err)
	}
	if durationOfWalk <= 0 {
		return fmt.Errorf("Ошибка: длительность прогулки < 0 %d", durationOfWalk)
	}
	ds.Duration = durationOfWalk

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	caloriesBurned, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, caloriesBurned), nil
}
