package main

import "unitconvert/units"
import "flag"
import "fmt"

func main() {
    fromUnit := flag.String("f", "ft", "unit converting from")
    toUnit := flag.String("t", "in", "unit converting to")
    convVal := flag.Float64("a", 1.0, "amount")
    flag.Parse()
    doConvert := length.Conv(*fromUnit, *toUnit, *convVal)
    fmt.Println(*convVal, *fromUnit, "=", doConvert, *toUnit)
}
