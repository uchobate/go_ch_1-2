package personaldata

import "fmt" 

type Personal struct {
	// Name — имя пользователя
	Name string
	// Weight — вес пользователя 
	Weight float64
	// Height — рост пользователя
	Height float64
}

func (p Personal) Print() {
	// Выводим имя пользователя 
	fmt.Printf("Имя: %s\n", p.Name)
	// Выводим вес пользователя 
	fmt.Printf("Вес: %.2f\n", p.Weight)
	// Выводим рост пользователя 
	fmt.Printf("Рост: %.2f\n", p.Height)
}
