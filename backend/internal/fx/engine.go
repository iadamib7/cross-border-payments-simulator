package fx

import (
	"fmt"
	"strings"

	"crossborder/backend/internal/domain"
)

type Engine struct {
	rates map[string]float64
}

func NewEngine() *Engine {
	return &Engine{rates: map[string]float64{
		"USD:USD": 1,
		"USD:EUR": 0.92,
		"EUR:USD": 1.09,
		"USD:GBP": 0.79,
		"GBP:USD": 1.27,
		"USD:GHS": 15.20,
		"GHS:USD": 0.0658,
		"USD:NGN": 1540,
		"NGN:USD": 0.000649,
		"EUR:GBP": 0.86,
		"GBP:EUR": 1.16,
	}}
}

func (e *Engine) Quote(from, to string) (domain.FXQuote, error) {
	from = strings.ToUpper(from)
	to = strings.ToUpper(to)
	key := from + ":" + to
	rate, ok := e.rates[key]
	if !ok {
		return domain.FXQuote{}, fmt.Errorf("unsupported currency pair %s/%s", from, to)
	}
	return domain.FXQuote{From: from, To: to, Rate: rate}, nil
}
