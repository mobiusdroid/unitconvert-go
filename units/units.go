package units

// Using a from unit (f), a to unit (t), and an amount (a)
// do the conversion math for regular measurements and return the result
// Here, f and t are float results of the base unit values
func convMeasurement(f, t, a float64) float64 {
  doMath := (a * f) / t
  return doMath
}

// Using a unit (u) and a map of units (m)
// check if the unit is in the map and return true if so
func checkUnit(u string, m map[string]float64) bool {
  if m[u] != 0 {
    return true
  }
  return false
}

// Using a from unit (f), a to unit (t), and an amount (a)
// Determine base values of the units and run the convert function
// then return the final result
func Time(f string, t string, a float64) float64 {
  timeu := make(map[string]float64)
  timeu["ms"] = (1.0 / 1000.0) / 60.0
  timeu["sec"] = 1.0 / 60.0
  timeu["min"] = 1.0 // base - minutes in a minute
  timeu["hr"] = 60.0
  timeu["day"] = 60.0 * 24.0
  timeu["wk"] = (60.0 * 24.0) * 7
  timeu["mo"] = ((60.0 * 24.0) * 365.0) / 12
  timeu["yr"] = (60.0 * 24.0) * 365.0
  if checkUnit(f, timeu) && checkUnit(t, timeu) {
    return convMeasurement(timeu[f], timeu[t], a)
  } else {
    return 0.0
  }
}

// Using a from unit (f), a to unit (t), and an amount (a)
// Determine base values of the units and run the convert function
// then return the final result
func Length(f string, t string, a float64) float64 {
  metric_base := 1.0 // millimeters in a millimeter
  imperial_base := 25.4000508001 // millimeters in an inch
  length := make(map[string]float64)
  length["mm"] = metric_base
  length["cm"] = metric_base*10.0
  length["in"] = imperial_base
  length["ft"] = imperial_base*12.0
  length["yd"] = imperial_base*36.0
  length["m"] = metric_base*1000.0
  length["km"] = metric_base*1000000.0
  length["mi"] = imperial_base*63360.0
  if checkUnit(f, length) && checkUnit(t, length) {
    return convMeasurement(length[f], length[t], a)
  } else {
    return 0.0
  }
}
