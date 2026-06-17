package main

import (
	"fmt"
	"math"
	"sort"
)

func newton(x0 float64, steps int) []float64 {
	sequence := make([]float64, 0, steps)
	sequence = append(sequence, x0)

	for i := 1; i < steps; i++ {
		sequence = append(sequence, newtonStep(sequence[i-1]))
	}

	return sequence
}

func newtonStep(x float64) float64 {
	return x - f(x)/df(x)
}

func oneTangent(x0 float64, steps int) []float64 {
	sequence := make([]float64, 0, steps)
	sequence = append(sequence, x0)

	for i := 1; i < steps; i++ {
		sequence = append(sequence, oneTangentStep(x0, sequence[i-1]))
	}

	return sequence
}

func oneTangentStep(x0 float64, x float64) float64 {
	return x - f(x)/df(x0)
}

func secant(x0 float64, x1 float64, steps int) []float64 {
	sequence := make([]float64, 0, steps)
	sequence = append(sequence, x0)
	sequence = append(sequence, x1)

	for i := 2; i < steps; i++ {
		sequence = append(sequence, secantStep(sequence[i-2], sequence[i-1]))
	}

	return sequence
}

func secantStep(x0 float64, x1 float64) float64 {
	return x1 - f(x1)*(x1-x0)/(f(x1)-f(x0))
}

func main() {
	x0 := 2.0

	steps := 5

	xNewton := newton(x0, steps)
	xTangent := oneTangent(x0, steps)
	xSecant := secant(x0, xNewton[1], steps)

	sqrt5 := math.Sqrt(5)

	fmt.Println("====Все итерации====")
	for i := 0; i < steps; i++ {
		fmt.Println("Шаг: ", i)
		fmt.Printf("Ньютон: %.15f. Одной касательной: %.15f. Секущей: %.15f\n", xNewton[i], xTangent[i], xSecant[i])
	}

	errNewton := math.Abs(xNewton[4] - sqrt5)
	errOneTangent := math.Abs(xTangent[4] - sqrt5)
	errSecant := math.Abs(xSecant[4] - sqrt5)
	fmt.Println("========Ошибки========")
	fmt.Printf("Ньютон |x4 - sqrt(5)| = %.15f\n", errNewton)
	fmt.Printf("Одной касательной |x4 - sqrt(5)| = %.15f\n", errOneTangent)
	fmt.Printf("Секущей |x4 - sqrt(5)| = %.15f\n", errSecant)

	type MethodError struct {
		Name  string
		Error float64
	}

	methods := []MethodError{
		{"Метод Ньютона", errNewton},
		{"Метод одной касательной", errOneTangent},
		{"Метод секущих", errSecant},
	}

	sort.Slice(methods, func(i, j int) bool {
		return methods[i].Error < methods[j].Error
	})

	fmt.Println("=======Сравнение ошибок======")
	for i, method := range methods {
		fmt.Println("Место: ", i+1, "Метод: ", method.Name, "Ошибка: ", method.Error)
	}

}

func f(x float64) float64 {
	return x*x - 5
}

func df(x float64) float64 {
	return 2 * x
}
