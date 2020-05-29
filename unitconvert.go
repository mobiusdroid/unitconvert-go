package main

import "unitconvert/units"
import "flag"
import "fmt"
import "os"
import "strings"

func main() {

    flag.Usage = func() {
      fmt.Fprintf(os.Stderr, "This is not helpful.\n")
      flag.PrintDefaults()
    }

    fromUnit := flag.String("f", "ft", "unit converting from")
    toUnit := flag.String("t", "in", "unit converting to")
    convVal := flag.Float64("a", 1.0, "amount")
    unitType := flag.String("m", "length", "type of unit")
    flag.Parse()

    unitFuncs := map[string]func(string, string, float64) float64{
      "Length": units.Length,
    }

    doConvert := unitFuncs[strings.Title(*unitType)](*fromUnit, *toUnit, *convVal)

    fmt.Println(*convVal, *fromUnit, "=", doConvert, *toUnit)

}
