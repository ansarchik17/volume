package main

import "fmt"

func main() {
	result := GetVolumeOfCuboid(10.3334, 20.33, 12.339)
	fmt.Println(result)
}

func GetVolumeOfCuboid(length, width, height float64) float64 {
	return length * width * height
}
