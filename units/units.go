package units

func convMeasurement(f, t, a float64) float64 {
  doMath := (a * f) / t
  return doMath
}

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
  return convMeasurement(length[f], length[t], a)
}
