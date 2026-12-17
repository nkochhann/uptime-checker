package pmeter

import "time"

func Measure(f func(), unit string) float64 {
	s := time.Now()
	f()
	t := time.Since(s)

	var ft float64

	switch unit {
	case "s":
		ft = t.Seconds()
	case "ms":
		ft = float64(t.Milliseconds())
	case "us":
		ft = float64(t.Microseconds())
	case "default":
		ft = float64(t.Nanoseconds())
	}

	return ft
}
