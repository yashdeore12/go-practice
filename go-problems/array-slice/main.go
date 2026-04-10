package main
import "fmt"

func main() {
	var arr[5] int = [5]int{1,2,3,4,5} ///this is how we declare an array in go and assign values to it
	fmt.Println(arr)	

	var arr2[5] int
	arr2[0]=25
	fmt.Println(arr2) ///this is how we declare an array in go and assign values to it later


	////slice 

	var arr3[] int 
	// now you need to push_back elements
	//we use append function 
	arr3 = append(arr3, 3);
	arr3 = append(arr3, 23);
	//always use arr3 = append(arr3, value) because append returns a new slice with the added element


	fmt.Println(arr3);

	

    
	
}