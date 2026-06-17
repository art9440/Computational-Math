package main

import (
	"fmt"
	"math"
)

func main() {
	I := math.E - 1
	var a float64 = 0
	var b float64 = 1

	S_h_10 := trapez(a, b, 10)
	S_h2_20 := trapez(a, b, 20)
	k := math.Log2(math.Abs(I-S_h_10) / math.Abs(I-S_h2_20))

	fmt.Println("Для n = 10 и n = 20")
	fmt.Printf("Точное значение интеграла I = %.15f\n", I)
	fmt.Printf("Метод трапеции S_h при n = 10: %.15f\n", S_h_10)
	fmt.Printf("Метод трапеции S_h/2 при n = 20: %.15f\n", S_h2_20)
	fmt.Printf("Число k: %.6f\n", k)
	fmt.Print("=======================\n")
	S_h_100 := trapez(a, b, 100)
	S_h2_200 := trapez(a, b, 200)

	k2 := math.Log2(math.Abs(I-S_h_100) / math.Abs(I-S_h2_200))

	fmt.Println("Для n = 100 и n = 200")
	fmt.Printf("Метод трапеции S_h при n = 100: %.15f\n", S_h_100)
	fmt.Printf("Метод трапеции S_h/2 при n = 200: %.15f\n", S_h2_200)
	fmt.Printf("Число k: %.6f\n", k2)

}

func trapez(a float64, b float64, n int) float64 {
	h := (b - a) / float64(n)
	y0 := f(a)
	yLast := f(b)

	sumMiddle := 0.0
	for i := 1; i < n; i++ {
		x := a + float64(i)*h
		sumMiddle += f(x)
	}

	return (h / 2) * (y0 + 2*sumMiddle + yLast)
}

func f(x float64) float64 {
	return math.Exp(x)
}
