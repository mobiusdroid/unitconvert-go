package main

import (
  "flag"
  "fmt"
  "os"
  "strings"
  "unitconvert/units"
)

func main() {

    flag.Usage = func() {
        fmt.Fprintf(os.Stderr, "Units available:\n")
        fmt.Fprintf(os.Stderr, "length: cm, ft, in, km, mi, m, mm, yd\n")
        fmt.Fprintf(os.Stderr, "time: day, hr, min, mo, ms, sec, wk, yr\n")
        fmt.Fprintf(os.Stderr, "mass: g, kg, lb, mg, oz\n")
        fmt.Fprintf(os.Stderr, "digital: B, kB, KiB, MB, MiB, GB, GiB, TB, TiB\n")
        fmt.Fprintf(os.Stderr, "         PB, PiB, EB, EiB, ZB, ZiB, YB, YiB\n\n")
        flag.PrintDefaults()
    }

    fromUnit := flag.String("f", "ft", "unit converting from")
    toUnit := flag.String("t", "in", "unit converting to")
    convVal := flag.Float64("a", 1.0, "amount")
    unitType := flag.String("m", "length", "type of unit")
    flag.Parse()

    unitTypeFixed := strings.Title(*unitType)

    unitFuncs := map[string]func(string, string, float64) float64{
        "Length": units.Length,
        "Time": units.Time,
        "Mass": units.Mass,
        "Digital": units.Digital,
    }

    value, ok := unitFuncs[unitTypeFixed]
    if ok {
        _ = value
        doConvert := unitFuncs[unitTypeFixed](*fromUnit, *toUnit, *convVal)
        fmt.Println(*convVal, *fromUnit, "=", doConvert, *toUnit)
    } else {
        fmt.Println("Unknown type of unit")
        os.Exit(1)
    }

}
