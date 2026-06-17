package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

type Param struct {
	a     float64
	b     float64
	c     float64
	eps   float64
	delta float64
	roots []float64
}

func main() {
	args := os.Args
	if len(args) == 6 {
		countEq(args[1], args[2], args[3], args[4], args[5])

	} else {
		fmt.Println("Incorrect input")
	}
}

func countEq(eps string, d string, a string, b string, c string) {
	params := Param{}
	var err error
	params.eps, err = strconv.ParseFloat(eps, 64)
	if err != nil {
		fmt.Println("Incorrect params a")
		panic(err)
	}

	params.a, err = strconv.ParseFloat(a, 64)
	if err != nil {
		fmt.Println("Incorrect params a")
		panic(err)
	}

	params.b, err = strconv.ParseFloat(b, 64)
	if err != nil {
		fmt.Println("Incorrect params b")
		panic(err)
	}

	params.c, err = strconv.ParseFloat(c, 64)
	if err != nil {
		fmt.Println("Incorrect params c")
		panic(err)
	}

	params.delta, err = strconv.ParseFloat(d, 64)
	if err != nil {
		fmt.Println("Incorrect params d")
		panic(err)
	}

	descrDeriv := 4 * (params.a*params.a - 3*params.b)

	if descrDeriv <= 0 {
		if math.Abs(f(0, params)) <= params.eps {
			params.roots = append(params.roots, 0)
		} else if f(0, params) < -params.eps {
			params.roots = append(params.roots, findRoot(0, math.Inf(1), params))
		} else if f(0, params) > params.eps {
			params.roots = append(params.roots, findRoot(math.Inf(-1), 0, params))
		}

	} else if descrDeriv > 0 {
		alpha := (-params.a - math.Sqrt(params.a*params.a-3*params.b)) / 3
		beta := (-params.a + math.Sqrt(params.a*params.a-3*params.b)) / 3

		if f(alpha, params) > params.eps && f(beta, params) > params.eps {
			params.roots = append(params.roots, findRoot(math.Inf(-1), alpha, params))
		} else if f(alpha, params) < -params.eps && f(beta, params) < -params.eps {
			params.roots = append(params.roots, findRoot(beta, math.Inf(1), params))
		} else if f(alpha, params) > params.eps && math.Abs(f(beta, params)) <= params.eps {
			params.roots = append(params.roots, beta, findRoot(math.Inf(-1), alpha, params))
		} else if math.Abs(f(alpha, params)) <= params.eps && f(beta, params) < -params.eps {
			params.roots = append(params.roots, alpha, findRoot(beta, math.Inf(1), params))
		} else if f(alpha, params) > params.eps && f(beta, params) < -params.eps {
			params.roots = append(params.roots,
				findRoot(math.Inf(-1), alpha, params),
				findRoot(alpha, beta, params),
				findRoot(beta, math.Inf(1), params))
		} else if math.Abs(f(alpha, params)) <= params.eps && math.Abs(f(beta, params)) <= params.eps {
			params.roots = append(params.roots, (alpha+beta)/2)
		}
	}

	fmt.Println("=== Roots ===")

	// Убираем дубликаты
	seen := map[int64]bool{}
	unique := []float64{}
	for _, r := range params.roots {
		key := int64(math.Round(r / params.eps))
		if !seen[key] {
			seen[key] = true
			unique = append(unique, r)
		}
	}

	fmt.Println("This equation has", len(unique), "roots")

	for _, r := range unique {
		fmt.Printf("%.8f (|f(x)|=%.2e)\n", r, math.Abs(f(r, params)))
	}
}

func f(x float64, params Param) float64 {
	return math.Pow(x, 3) + params.a*math.Pow(x, 2) + params.b*x + params.c
}

func bound(params Param) float64 {
	m := math.Max(math.Abs(params.a), math.Max(math.Abs(params.b), math.Abs(params.c)))
	return 1 + m
}

func findRoot(a float64, b float64, params Param) float64 {
	start := a
	finish := b

	if b == math.Inf(1) {
		R := bound(params)
		finish = findInterval(start, R, params, 1) // вправо
	} else if a == math.Inf(-1) {
		R := bound(params)
		start = findInterval(finish, -R, params, -1) // влево
	}

	fa := f(start, params)
	if math.Abs(fa) <= params.eps {
		return start
	}
	fb := f(finish, params)
	if math.Abs(fb) <= params.eps {
		return finish
	}

	if fa*fb > 0 {
		panic("findRoot called with a non-bracketing interval")
	}

	maxIt := 200

	for it := 0; it < maxIt; it++ {
		c := 0.5 * (start + finish)
		fc := f(c, params)

		if math.Abs(f(c, params)) <= params.eps {
			return c
		}

		if fa*fc < 0 {
			finish = c
			fb = fc
		} else {
			start = c
			fa = fc
		}
	}

	return 0.5 * (start + finish)
}

// поиск границ отрезка, где лежит корень
func findInterval(start float64, edge float64, params Param, sign float64) float64 {
	R := bound(params)
	left, right := -R, R
	if edge < left {
		edge = left
	}
	if edge > right {
		edge = right
	}

	idx := 1.0
	fstart := f(start, params)

	if math.Abs(fstart) <= params.eps {
		return start
	}

	for {
		next := start + sign*idx*params.delta

		if sign > 0 && next > edge {
			next = edge
		}
		if sign < 0 && next < edge {
			next = edge
		}

		fnext := f(next, params)

		//попадание в ноль
		if math.Abs(fnext) <= params.eps {
			return next
		}
		//смена знака
		if fstart*fnext < 0 {
			return next
		}

		if next == edge {
			panic("interval not found within bounds")
		}

		idx++
		if idx > 1e9 {
			panic("too many steps when localizing interval")
		}
	}
}
