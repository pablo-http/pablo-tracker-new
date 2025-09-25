package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/pablo-http/pablo-tracker-new/internal/personaldata"
	"github.com/pablo-http/pablo-tracker-new/internal/spentenergy"
)

// Training — данные о тренировке.
type Training struct {
	Steps                 int           // количество шагов
	TrainingType          string        // тип тренировки: "run" или "walk"
	Duration              time.Duration // длительность тренировки
	personaldata.Personal               // встроенные персональные данные (Name, Weight, Height) + метод Print()
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("некорректный формат данных: ожидается 'шаги,Тип,длительность'")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || steps <= 0 {
		return errors.New("некорректное количество шагов")
	}
	t.Steps = steps

	t.TrainingType = strings.TrimSpace(parts[1])

	dur, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if err != nil || dur <= 0 {
		return errors.New("некорректная длительность")
	}
	t.Duration = dur

	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 {
		return "", errors.New("шаги должны быть > 0")
	}
	if t.Weight <= 0 || t.Height <= 0 {
		return "", errors.New("некорректные персональные данные (вес/рост)")
	}
	if t.Duration <= 0 {
		return "", errors.New("длительность должна быть > 0")
	}

	distKm := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		cals float64
		err  error
	)

	switch strings.ToLower(strings.TrimSpace(t.TrainingType)) {
	case "run", "бег":
		cals, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "walk", "ходьба":
		cals, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distKm, speed, cals,
	)
	return info, nil
}
