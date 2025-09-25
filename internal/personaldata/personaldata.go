package personaldata

import "fmt"

type Personal struct {
	Name   string  // имя
	Weight float64 // кг
	Height float64 // м
}

func (p Personal) Print() {
	fmt.Printf("Пользователь: %s\nВес: %.1f кг\nРост: %.2f м\n", p.Name, p.Weight, p.Height)
}
