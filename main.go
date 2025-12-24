package main

import "fmt"

func main(){
	students:=make(map[string]int)

	students ["Sawad"]=97
	students ["Finan"]=54
	students ["Suhail"]=23
	students ["Aiman"]=99

	fmt.Println(students)

	students ["Finan"]=69

	fmt.Println(students)
}