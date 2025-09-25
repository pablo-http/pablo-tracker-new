package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/pablo-http/pablo-tracker-new/internal/personaldata"
	"github.com/pablo-http/pablo-tracker-new/internal/spentenergy"
)

type DaySteps struct {
	Steps                 int           // количество шагов за прогулку/день
	Duration              time.Duration // длительность прогулки
	personaldata.Personal               // персональные данные (Name, Weight, Height)
}

// Parse парсит строку формата "3456,3h00m" → шаги, длительность.
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("некорректный формат данных: ожидается 'шаги,длительность'")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || steps <= 0 {
		return errors.New("некорректное количество шагов")
	}
	ds.Steps = steps

	dur, err := time.ParseDuration(strings.TrimSpace(parts[1]))
	if err != nil || dur <= 0 {
		return errors.New("некорректная длительность")
	}
	ds.Duration = dur

	return nil
}

// ActionInfo формирует строку с информацией о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", errors.New("шаги должны быть > 0")
	}
	if ds.Weight <= 0 || ds.Height <= 0 {
		return "", errors.New("некорректные персональные данные (вес/рост)")
	}
	if ds.Duration <= 0 {
		return "", errors.New("длительность должна быть > 0")
	}

	distKm := spentenergy.Distance(ds.Steps, ds.Height)
	speed := spentenergy.MeanSpeed(ds.Steps, ds.Height, ds.Duration)

	cals, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf(
		"Тип активности: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
		ds.Duration.Hours(), distKm, speed, cals,
	)
	return info, nil
}
