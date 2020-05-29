package main

import "unitconvert/units"
import "flag"
import "fmt"
import "os"
import "strings"

func main() {

    fromUnit := flag.String("f", "ft", "unit converting from")
    toUnit := flag.String("t", "in", "unit converting to")
    convVal := flag.Float64("a", 1.0, "amount")
    flag.Parse()

    unitType := strings.Title(os.Args[1])

    unitFuncs := map[string]func(string, string, float64) float64{
      "Length": units.Length,
    }

    doConvert := unitFuncs[unitType](*fromUnit, *toUnit, *convVal)

    fmt.Println(*convVal, *fromUnit, "=", doConvert, *toUnit)

}
