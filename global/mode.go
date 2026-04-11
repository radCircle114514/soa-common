package global

import (
	"flag"
	"os"
)

var Mode string

const DEV = "dev"
const TEST = "test"
const PROD = "prod"

var ModeMap = map[string]string{
	DEV:  "开发环境",
	TEST: "测试环境",
	PROD: "生产环境",
}

// JudgeMode determines the mode from command line arguments
// Usage: ./app prod or ./app test (defaults to dev)
func JudgeMode() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "prod":
			Mode = PROD
			return
		case "test":
			Mode = TEST
			return
		}
	}
	Mode = DEV
}

// JudgeTestMode determines the mode from flag arguments
func JudgeTestMode() {
	args := flag.Args()
	if len(args) >= 1 {
		switch args[0] {
		case "prod":
			Mode = PROD
			return
		case "test":
			Mode = TEST
			return
		}
	}
	Mode = DEV
}

// IsProd returns true if running in production mode
func IsProd() bool {
	return Mode == PROD
}

// IsTest returns true if running in test mode
func IsTest() bool {
	return Mode == TEST
}

// IsDev returns true if running in development mode
func IsDev() bool {
	return Mode == DEV
}
