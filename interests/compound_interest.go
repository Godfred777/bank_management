package interests

import (
	"fmt"
)

type CompoundInterestCalculator struct {
	Principal float64
	Rate      float64
	Time      float64
}

func (ic *CompoundInterestCalculator) CompoundInterest() float64 {
	for i := 0; i < int(ic.Time); i++ {
		ic.Principal += (ic.Principal * ic.Rate) / 100
	}
	fmt.Printf("The Compund interest is %f", ic.Principal)
	return ic.Principal
}
