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
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	if datastring == "" {
		return errors.New("invalid format")
	}

	elem := strings.Split(datastring, ",")
	if len(elem) != 3 {
		return errors.New("invalid format")
	}

	stepsStr := strings.TrimSpace(elem[0])

	t.Steps, err = strconv.Atoi(stepsStr)

	if err != nil || t.Steps <= 0 {
		return errors.New("invalid format")
	}

	t.TrainingType = strings.TrimSpace(elem[1])

	durationStr := strings.TrimSpace(elem[2])

	t.Duration, err = time.ParseDuration(durationStr)

	if err != nil || t.Duration <= 0 {
		return errors.New("invalid format")
	}

	return
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceKm := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var countCalories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		countCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		countCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	durationHours := t.Duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, durationHours, distanceKm, meanSpeed, countCalories)

	return result, nil
}
