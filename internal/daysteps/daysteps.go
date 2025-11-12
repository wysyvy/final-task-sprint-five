package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	if datastring == "" {
		return errors.New("invalid format")
	}

	elem := strings.Split(datastring, ",")
	if len(elem) != 2 {
		return errors.New("invalid format")
	}

	stepsStr := strings.TrimSpace(elem[0])

	if stepsStr != strings.TrimSpace(stepsStr) || stepsStr != elem[0] {
		return errors.New("invalid format")
	}

	ds.Steps, err = strconv.Atoi(stepsStr)

	if err != nil || ds.Steps <= 0 {
		return errors.New("invalid format")
	}

	durationStr := strings.TrimSpace(elem[1])

	if durationStr != strings.TrimSpace(durationStr) || durationStr != elem[1] {
		return errors.New("invalid format")
	}

	ds.Duration, err = time.ParseDuration(durationStr)

	if err != nil || ds.Duration <= 0 {
		return errors.New("invalid format")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	countCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, countCalories)

	return result, nil
}
