package main

import "fmt"

func main() {
	fmt.Println("Hello, Wlcome to Array in golang")

	var frutslist [5]string
	frutslist[0] = "Apple"
	frutslist[1] = "Mango"
	frutslist[2] = "Banana"
	frutslist[3] = "Grapes"
	frutslist[4] = "Pineapple"
	fmt.Println(frutslist)

	var veglist = [3]string{"Potato", "Tomato", "Cabbage"}
	fmt.Println(veglist)

	fmt.Println("Let's start slices")

	var frutSlistSlices = []string{"Apple", "Mango", "Banana", "Grapes", "Pineapple"}
	fmt.Println(frutSlistSlices)
	frutSlistSlices = append(frutSlistSlices, "Watermelon")
	fmt.Println(frutSlistSlices)

	highScores := make([]int, 4)
	highScores[0] = 234
	highScores[1] = 345
	highScores[2] = 456
	highScores[3] = 567
	fmt.Println(highScores)
	highScores = append(highScores, 678, 789, 890)
	fmt.Println(highScores)
}