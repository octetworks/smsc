package process

import "fmt"

type ExitCode int

func (c ExitCode) Code() int {
	return int(c)
}

const (
	ExitOK          ExitCode = 0
	ExitErr         ExitCode = 1
	ExitUsage       ExitCode = 64
	ExitDataErr     ExitCode = 65
	ExitNoInput     ExitCode = 66
	ExitNoUser      ExitCode = 67
	ExitNoHost      ExitCode = 68
	ExitUnavailable ExitCode = 69
	ExitSoftware    ExitCode = 70
	ExitOSErr       ExitCode = 71
	ExitOSFile      ExitCode = 72
	ExitCantCreate  ExitCode = 73
	ExitIOErr       ExitCode = 74
	ExitTempFail    ExitCode = 75
	ExitProtocol    ExitCode = 76
	ExitNoPerm      ExitCode = 77
	ExitConfig      ExitCode = 78
)

var ExitCodes = map[ExitCode]string{
	ExitOK:          "successful termination",
	ExitErr:         "unspecified error",
	ExitUsage:       "command line usage error",
	ExitDataErr:     "data format error",
	ExitNoInput:     "cannot open input",
	ExitNoUser:      "addressee unknown",
	ExitNoHost:      "host name unknown",
	ExitUnavailable: "service unavailable",
	ExitSoftware:    "internal software error",
	ExitOSErr:       "system error",
	ExitOSFile:      "critical OS file missing",
	ExitCantCreate:  "can't create output file",
	ExitIOErr:       "input/output error",
	ExitTempFail:    "temporary failure",
	ExitProtocol:    "remote error in protocol",
	ExitNoPerm:      "permission denied",
	ExitConfig:      "configuration error",
}

func (c ExitCode) String() string {
	desc, ok := ExitCodes[c]
	if !ok {
		desc = "unknown"
	}

	return fmt.Sprintf("%d (%s)", c, desc)
}
