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
        fmt.Fprintf(os.Stderr, "length: mm, cm, in, ft, yd, m, km, mi\n")
        fmt.Fprintf(os.Stderr, "time: ms, sec, min, hr, day, wk, mo, yr\n")
        fmt.Fprintf(os.Stderr, "mass: mg, g, oz, lb, kg\n")
        fmt.Fprintf(os.Stderr, "digital: B, kB, KiB, MB, MiB, GB, GiB, TB, TiB\n" +
                               "         PB, PiB, EB, EiB, ZB, ZiB, YB, YiB\n")
        fmt.Fprintf(os.Stderr, "volume: ml, tsp, tbsp, floz, cup, pt, qt, gal\n" +
                               "        l, in3, ft3\n\n")
        fmt.Fprintf(os.Stderr, "Usage example:\n")
        fmt.Fprintf(os.Stderr, "./unitconvert -f=gal -t=floz -a=1 -m=volume\n\n")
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
        "Volume": units.Volume,
    }

    setFlags := make(map[string]bool)
    flag.Visit(func(f *flag.Flag) {
        setFlags[f.Name] = true
    })

    allFlags := []string{}
    flag.VisitAll(func(f *flag.Flag) {
        allFlags = append(allFlags, f.Name)
        if !setFlags[f.Name] {
            fmt.Println("-"+f.Name, "not set")
        }
    })

    if len(setFlags) != len(allFlags) {
        fmt.Println("All flags are required")
        flag.Usage()
        os.Exit(1)
    }

    value, ok := unitFuncs[unitTypeFixed]
    if ok {
        _ = value
        doConvert := unitFuncs[unitTypeFixed](*fromUnit, *toUnit, *convVal)
        fmt.Println(*convVal, *fromUnit, "=", doConvert, *toUnit)
    } else {
        fmt.Println("Unknown type of unit")
        flag.Usage()
        os.Exit(1)
    }

}
