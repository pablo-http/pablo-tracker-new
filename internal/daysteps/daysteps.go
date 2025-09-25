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
func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("некорректный формат данных: ожидается 'шаги,длительность'")
	}

	// ВАЖНО: пробелы вокруг шагов не допускаются
	stepsStr := parts[0]
	if stepsStr != strings.TrimSpace(stepsStr) {
		return errors.New("некорректное количество шагов")
	}
	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return errors.New("некорректное количество шагов")
	}
	ds.Steps = steps

	// Длительность — можно триммить края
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
	cals, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distKm, cals,
	), nil
}
