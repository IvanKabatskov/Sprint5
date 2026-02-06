package personaldata

import "fmt"

type Personal struct {
	Name           string
	Weight, Height float64
}

func (p Personal) Print() {
	// Создание сообщения вывода данны структуры Personal
	msg := fmt.Sprintf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
	// Вывод данных структуры Personal на экран
	fmt.Print(msg)
}
