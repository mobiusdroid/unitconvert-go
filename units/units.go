package units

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
