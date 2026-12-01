package appearance

// AccentRGB задаёт общий цвет акцента WebUI и экранных элементов.
func AccentRGB(name string) uint32 {
	switch name {
	case AccentMint:
		return 0x79dfb6
	case AccentLilac:
		return 0xc3a7ff
	case AccentSky:
		return 0x86caff
	case AccentRose:
		return 0xf3a4bd
	case AccentPeach:
		return 0xffb48a
	default:
		return 0xffd23f
	}
}
