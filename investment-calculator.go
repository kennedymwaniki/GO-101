package main

import "fmt"

func main(){
	var principle = 1000.0
	var rate = 5.5
	var time = 10.0  // years

	var futureValue = principle * (1 + rate/100 * time)

	var interest = (principle * rate * time) / 100
	fmt.Print("The interest is: ", interest)
	fmt.Print(" The future value is: ", futureValue)
}