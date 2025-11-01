package interests

import "fmt"

type SimpleInterestCalculator struct {
	Principal float64
	Rate      float64
	Time      float64
}

func (ic *SimpleInterestCalculator) SimpleInterest() float64 {
	interest := (ic.Principal * ic.Rate * ic.Time) / 100
	fmt.Printf("The Simple Interest is: %.2f\n", interest)
	return interest
}
