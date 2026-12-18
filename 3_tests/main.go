package main

import "fmt"

const (
	MOBILE     = "mob"
	DESKTOP    = "des"
	SMARTWATCH = "smw"
)

func GetVersion(platform string) string {
	switch platform {
	case MOBILE:
		return "Version 0.0.1"
	case DESKTOP:
		return "Version 1.0.0"
	case SMARTWATCH:
		return "Coming soon"
	default:
		return "Unsupported platform"
	}
}

func main() {
	fmt.Println(GetVersion(MOBILE))
}
