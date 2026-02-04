package charset

// CustomChar represents a custom 5x8 pixel character for HD44780
// Each byte represents one row, with the lower 5 bits being the pixels
type CustomChar [8]byte

// Common custom characters for icons
var (
	// Heart icon
	Heart = CustomChar{
		0b00000,
		0b01010,
		0b11111,
		0b11111,
		0b11111,
		0b01110,
		0b00100,
		0b00000,
	}

	// Thermometer icon
	Thermometer = CustomChar{
		0b00100,
		0b01010,
		0b01010,
		0b01010,
		0b01110,
		0b11111,
		0b11111,
		0b01110,
	}

	// Droplet/water icon
	Droplet = CustomChar{
		0b00100,
		0b00100,
		0b01010,
		0b01010,
		0b10001,
		0b10001,
		0b10001,
		0b01110,
	}

	// Sun icon
	Sun = CustomChar{
		0b00100,
		0b10101,
		0b01110,
		0b11111,
		0b01110,
		0b10101,
		0b00100,
		0b00000,
	}

	// Moon icon
	Moon = CustomChar{
		0b00000,
		0b01110,
		0b11000,
		0b10000,
		0b10000,
		0b11000,
		0b01110,
		0b00000,
	}

	// Bell/alert icon
	Bell = CustomChar{
		0b00100,
		0b01110,
		0b01110,
		0b01110,
		0b11111,
		0b00000,
		0b00100,
		0b00000,
	}

	// Check mark
	Check = CustomChar{
		0b00000,
		0b00001,
		0b00011,
		0b10110,
		0b11100,
		0b01000,
		0b00000,
		0b00000,
	}

	// X mark
	Cross = CustomChar{
		0b00000,
		0b10001,
		0b01010,
		0b00100,
		0b01010,
		0b10001,
		0b00000,
		0b00000,
	}

	// BarEmpty - lines at top and bottom for bar graph empty spaces
	BarEmpty = CustomChar{
		0b11111,
		0b10001,
		0b10001,
		0b10001,
		0b10001,
		0b10001,
		0b10001,
		0b11111,
	}

	BarHalf = CustomChar{
		0b11111,
		0b11101,
		0b11101,
		0b11101,
		0b11101,
		0b11101,
		0b11101,
		0b11111,
	}
)

// IconSet maps icon names to custom characters
var IconSet = map[string]CustomChar{
	"heart":       Heart,
	"thermometer": Thermometer,
	"droplet":     Droplet,
	"water":       Droplet,
	"sun":         Sun,
	"moon":        Moon,
	"bell":        Bell,
	"alert":       Bell,
	"check":       Check,
	"cross":       Cross,
	"x":           Cross,
	"bar_empty":   BarEmpty,
}

// GetIcon returns a custom character by name
func GetIcon(name string) (CustomChar, bool) {
	icon, ok := IconSet[name]
	return icon, ok
}
