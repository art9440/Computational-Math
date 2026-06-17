package main

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
)

type Coeffs struct {
	A []float64 // len n-1
	B []float64 // len n-1
	C []float64 // len n
	D []float64 // len n-1
	X []float64 // узлы
}

// Метод прогонки
func thomas(lower, main, upper, b []float64) ([]float64, error) {
	m := len(main)
	if !(len(b) == m && len(lower) == m-1 && len(upper) == m-1) {
		return nil, errors.New("dimension mismatch in thomas")
	}
	if m == 0 {
		return []float64{}, nil
	}
	mc := append([]float64(nil), main...)
	uc := append([]float64(nil), upper...)
	bc := append([]float64(nil), b...)

	for i := 1; i < m; i++ {
		if mc[i-1] == 0 {
			return nil, errors.New("zero pivot in thomas forward")
		}
		alpha := lower[i-1] / mc[i-1]
		mc[i] -= alpha * uc[i-1]
		bc[i] -= alpha * bc[i-1]
	}
	if mc[m-1] == 0 {
		return nil, errors.New("zero pivot at the end")
	}
	x := make([]float64, m)
	x[m-1] = bc[m-1] / mc[m-1]
	for i := m - 2; i >= 0; i-- {
		x[i] = (bc[i] - uc[i]*x[i+1]) / mc[i]
	}
	return x, nil
}

// Натуральный сплайн
func BuildSpline(x, y []float64) (Coeffs, error) {
	n := len(x)
	if n != len(y) || n < 2 {
		return Coeffs{}, errors.New("invalid sizes")
	}
	for i := 0; i < n-1; i++ {
		if !(x[i] < x[i+1]) {
			return Coeffs{}, errors.New("x must be strictly increasing")
		}
	}
	h := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		h[i] = x[i+1] - x[i]
	}
	m := n - 2
	c := make([]float64, n)
	if m > 0 {
		lower := make([]float64, m-1)
		main := make([]float64, m)
		upper := make([]float64, m-1)
		g := make([]float64, m)
		for i := 0; i < m-1; i++ {
			lower[i] = h[i+1]             // h_i
			upper[i] = h[i]               // h_{i-1}
			main[i] = 2 * (h[i] + h[i+1]) // 2(h_{i-1}+h_i)
		}
		main[m-1] = 2 * (h[m-1] + h[m]) // последний элемент главной диагонали
		for i := 0; i < m; i++ {
			g[i] = 6 * ((y[i+2]-y[i+1])/h[i+1] - (y[i+1]-y[i])/h[i])
		}
		cint, err := thomas(lower, main, upper, g)
		if err != nil {
			return Coeffs{}, err
		}
		copy(c[1:n-1], cint)
	}
	a := make([]float64, n-1)
	b := make([]float64, n-1)
	d := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		a[i] = y[i]
		d[i] = (c[i+1] - c[i]) / h[i]
		b[i] = (y[i+1]-y[i])/h[i] - (h[i]/6.0)*(2*c[i]+c[i+1])
	}
	return Coeffs{A: a, B: b, C: c, D: d, X: append([]float64(nil), x...)}, nil
}

// ищем значение сплайна
func (cf Coeffs) EvalAt(t float64) float64 {
	// зажимаем t в [x0, x_{n-1}]
	if t < cf.X[0] {
		t = cf.X[0]
	} else if t > cf.X[len(cf.X)-1] {
		t = cf.X[len(cf.X)-1]
	}
	// ищем интервал i: X[i] ≤ t < X[i+1]
	i := sort.Search(len(cf.X)-1, func(k int) bool { return cf.X[k+1] > t })
	if i >= len(cf.X)-1 {
		i = len(cf.X) - 2
	}
	dx := t - cf.X[i]
	return cf.A[i] + cf.B[i]*dx + 0.5*cf.C[i]*dx*dx + (1.0/6.0)*cf.D[i]*dx*dx*dx
}

// равномерно разбиваем отрезок на n точек
func linspace(a, b float64, n int) []float64 {
	if n < 2 {
		return []float64{a}
	}
	out := make([]float64, n)
	step := (b - a) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = a + float64(i)*step
	}
	return out
}

// считаем y=|x|
func absArray(xs []float64) []float64 {
	out := make([]float64, len(xs))
	for i, v := range xs {
		out[i] = math.Abs(v)
	}
	return out
}

// координаты для графика
func makeXY(xs, ys []float64) plotter.XYs {
	pts := make(plotter.XYs, len(xs))
	for i := range xs {
		pts[i].X = xs[i]
		pts[i].Y = ys[i]
	}
	return pts
}

func evalMany(cf Coeffs, xs []float64) []float64 {
	out := make([]float64, len(xs))
	for i, t := range xs {
		out[i] = cf.EvalAt(t)
	}
	return out
}

func drawCase(n int, L, R float64) error {
	// узлы и значения |x|
	x := linspace(L, R, n)
	y := absArray(x)

	// строим сплайн
	cf, err := BuildSpline(x, y)
	if err != nil {
		return err
	}

	//сетка
	dense := linspace(L, R, 2001)
	yTrue := absArray(dense)
	ySpline := evalMany(cf, dense)

	// график
	p := plot.New()
	p.Title.Text = fmt.Sprintf("Кубический сплайн для |x|, n=%d", n)
	p.X.Label.Text = "x"
	p.Y.Label.Text = "y"
	p.Add(plotter.NewGrid())

	//|x|
	lineTrue, err := plotter.NewLine(makeXY(dense, yTrue))
	if err != nil {
		return err
	}
	//Сплайн
	lineSpline, err := plotter.NewLine(makeXY(dense, ySpline))
	if err != nil {
		return err
	}
	//Узлы
	scNodes, err := plotter.NewScatter(makeXY(x, y))
	if err != nil {
		return err
	}
	scNodes.Radius = 1.8

	plotutil.AddLines(p,
		"|x|", lineTrue,
		"Сплайн", lineSpline,
	)
	p.Add(scNodes)
	p.Legend.Top = true

	file := fmt.Sprintf("spline_n_%d.png", n)
	if err := p.Save(900, 600, file); err != nil {
		return err
	}
	fmt.Println("saved:", file)
	return nil
}

func main() {
	nodes := []int{3, 5, 11, 21, 101}
	L, R := -1.0, 1.0
	for _, n := range nodes {
		if err := drawCase(n, L, R); err != nil {
			panic(err)
		}
	}
}
