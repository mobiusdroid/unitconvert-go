package units

import "math"

type Measure struct {
    units map[string]float64
}

func (e Measure) convert(f string, t string, a float64) float64 {
    if e.units[f] != 0 && e.units[t] != 0 {
        doMath := (a * e.units[f]) / e.units[t]
        return doMath
    } else {
        return 0
    }
}

func Length(f string, t string, a float64) float64 {
    metricBase := 1.0 // millimeters in a millimeter
    imperialBase := 25.4000508001 // millimeters in an inch
    e := new(Measure)
    e.units = make(map[string]float64)
    e.units["mm"] = metricBase
    e.units["cm"] = metricBase * 10.0
    e.units["in"] = imperialBase
    e.units["ft"] = imperialBase * 12.0
    e.units["yd"] = imperialBase * 36.0
    e.units["m"] = metricBase * 1000.0
    e.units["km"] = metricBase * 1000000.0
    e.units["mi"] = imperialBase * 63360.0
    return e.convert(f, t, a)
}

func Mass(f string, t string, a float64) float64 {
    metricBase := 1.0 // metric base - grams in a gram
    imperialBase := 28.349523125 // imperial base - grams in an ounce
    e := new(Measure)
    e.units = make(map[string]float64)
    e.units["mg"] = metricBase / 1000.0
    e.units["g"] = metricBase
    e.units["oz"] = imperialBase
    e.units["lb"] = imperialBase * 16.0
    e.units["kg"] = metricBase * 1000.0
    return e.convert(f, t, a)
}

func Time(f string, t string, a float64) float64 {
    e := new(Measure)
    e.units = make(map[string]float64)
    e.units["ms"] = (1.0 / 1000.0) / 60.0
    e.units["sec"] = 1.0 / 60.0
    e.units["min"] = 1.0 // base - minutes in a minute
    e.units["hr"] = 60.0
    e.units["day"] = 60.0 * 24.0
    e.units["wk"] = (60.0 * 24.0) * 7
    e.units["mo"] = ((60.0 * 24.0) * 365.0) / 12
    e.units["yr"] = (60.0 * 24.0) * 365.0
    return e.convert(f, t, a)
}

func Digital(f string, t string, a float64) float64 {
    decBase := 1000.0 // decimal base - bytes in a byte
    binBase := 1024.0 // binary base - bytes in a byte
    e := new(Measure)
    e.units = make(map[string]float64)
    e.units["B"] = decBase / decBase
    e.units["kB"] = decBase
    e.units["KiB"] = binBase
    e.units["MB"] = math.Pow(decBase, 2)
    e.units["MiB"] = math.Pow(binBase, 2)
    e.units["GB"] = e.units["MB"] * decBase
    e.units["GiB"] = e.units["MiB"] * binBase
    e.units["TB"] = e.units["GB"] * decBase
    e.units["TiB"] = e.units["GiB"] * binBase
    e.units["PB"] = e.units["TB"] * decBase
    e.units["PiB"] = e.units["TiB"] * binBase
    e.units["EB"] = e.units["PB"] * decBase
    e.units["EiB"] = e.units["PiB"] * binBase
    e.units["ZB"] = e.units["EB"] * decBase
    e.units["ZiB"] = e.units["EiB"] * binBase
    e.units["YB"] = e.units["ZB"] * decBase
    e.units["YiB"] = e.units["ZiB"] * binBase
    return e.convert(f, t, a)
}

func Volume(f string, t string, a float64) float64 {
    metricBase := 1.0 // milliliters in a milliliter
    usCustomaryBase := 4.92892159375 // milliliters in a teaspoon
    //imperialBase := 5.916666666666667 // milliliters in a teaspoon
    e := new(Measure)
    e.units = make(map[string]float64)
    e.units["ml"] = metricBase
    e.units["tsp"] = usCustomaryBase
    e.units["tbsp"] = usCustomaryBase * 3.0
    e.units["floz"] = usCustomaryBase * 6.0
    e.units["cup"] = usCustomaryBase * 48.0
    e.units["pt"] = usCustomaryBase * 96.0
    e.units["qt"] = usCustomaryBase * 192.0
    e.units["gal"] = usCustomaryBase * 768.0
    e.units["l"] = metricBase * 1000.0
    e.units["in3"] = (usCustomaryBase * 768.0) / 231
    e.units["ft3"] = ((usCustomaryBase * 768.0) / 231) * 1728
    return e.convert(f, t, a)
}
