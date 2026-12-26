type Car struct {
	Position int
	Speed int
}

func carFleet(target int, position []int, speed []int) int {
	cars := make([]Car, 0, 0)
	stack := make([]Car, 0, 0)
	var fleets int = 0
	for i := range position {
		cars = append(cars, Car{
			Position: position[i],
			Speed: speed[i],
		})
	}
	sort.Slice(cars, func(i, j int) bool {
		return cars[i].Position > cars[j].Position
	})

	for _, car := range cars {
		time := float64(target - car.Position) / float64(car.Speed)
		for len(stack) != 0 && time > (float64(target - stack[len(stack) - 1].Position) / float64(stack[len(stack) - 1].Speed)) {
			stack = stack[:len(stack) - 1]
		}
		if len(stack) == 0 {
			fleets++
		}
		stack = append(stack, car)
	}
	
	return fleets
}
