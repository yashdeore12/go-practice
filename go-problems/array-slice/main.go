package main
import "fmt"

func main() {
	var arr[5] int = [5]int{1,2,3,4,5} ///this is how we declare an array in go and assign values to it
	fmt.Println(arr)	

	var arr2[5] int
	arr2[0]=25
	fmt.Println(arr2) ///this is how we declare an array in go and assign values to it later

	var arr3[] int = []int{1,2,3,4,5} //let go decide the size of array and assign values to it
	fmt.Println(arr3)

    
	
}