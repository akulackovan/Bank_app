package util

func RublesToKopeks(rubles float64) int64 {
	return int64(rubles * 100)
}

func KopeksToRubles(kopeks int64) float64 {
	return float64(kopeks) / 100
}
