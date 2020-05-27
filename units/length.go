package length

import "unitconvert/utils"

func Conv(f string, t string, a float64) float64 {
  //metric_base := 1.0 // millimeters in a millimeter
  imperial_base := 25.4000508001 // millimeters in an inch
  length := make(map[string]float64)
  length["in"] = imperial_base
  length["ft"] = imperial_base*12.0
  return conversions.Basic(length[f], length[t], a)
}
