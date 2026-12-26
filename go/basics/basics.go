package main

import (
	"fmt"
	"os/exec"
	"log"
)

type Student struct {
	name string
	age  int
}

func swap(a int, b int) {
	temp := a
	a = b
	b = temp
}

func executeCommand() {
	fmt.Println("Started git commands")

	addCmd := exec.Command("git", "add", "-A")
	if out, err := addCmd.CombinedOutput(); err != nil {
		log.Fatalf("git add failed: %v\n%s", err, out)
	}

	commitCmd := exec.Command("git", "commit", "-m", "chore: add basics of golang")
	if out, err := commitCmd.CombinedOutput(); err != nil {
		log.Fatalf("git commit failed: %v\n%s", err, out)
	}

	fmt.Println("Successful git commands")
}


func calculator(a int, b int) (int, int, int, int) {
	add := a + b
	minus := a - b
	multiply := a * b

	var divide int
	if b != 0 {
		divide = a / b
	}

	return add, minus, multiply, divide
}

func main() {
	fmt.Println("Hello Golang")

	var name = "rajarshi chakraborty"
	fmt.Println("Name :", name)

	var age int = 22
	var temperature any = "10 degree"
	temperature = 10

	for i := 0; i < 10; i++ {
		if age >= 18 {
			age--
			fmt.Println("eligible to vote")
		}
	}

	fmt.Println(temperature)

	student := Student{
		name: "Rajarshi",
		age:  50,
	}

	fmt.Println("Student:", student.name)
	fmt.Println("age:", student.age)

	/*  Arrays */

	names := [5]string{"Rajarshi", "Byomkesh", "Sherlock"}

	for i := 0; i < len(names); i++ {
		fmt.Println(i, "th name is", names[i])
	}

	sum, diff, prod, quot := calculator(10, 5)
	fmt.Println("Add:", sum)
	fmt.Println("Minus:", diff)
	fmt.Println("Multiply:", prod)
	fmt.Println("Divide:", quot)

	executeCommand()

}

/*
package main

import "fmt"

type Player struct {
	Name string
	Score int
}

func main(){
	for i:=0;i<5;i++{
		fmt.Println("Hello World")
	}

	hero := Player{Name:"Sachin Tendulkar", Score:200}

	hero.DisplayInfo()
	hero.IncrementScore()
	hero.DisplayInfo()
}



func (p Player) DisplayInfo(){
	fmt.Printf("Player: %s | Score: %d\n", p.Name, p.Score)
}

func (p *Player) IncrementScore(){
	p.Score++;
}*/
