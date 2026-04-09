package main 
import "fmt"
func main() {

	var a int 

	a = 10;    // okay so earlier which we declared a vaariable we didnt mentioned its datatype 
	//becuase we immediatly gave it value. but here we need to declare because we are declaring afterwards 
	fmt.Scan(&a) //always use pointer while taking input from user

	fmt.Printf("this is a data: %v \n", a)

	


}
