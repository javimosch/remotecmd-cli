package main

import "strings"

// Exit codes for script-friendly error handling.
// Scripts can check these codes to determine what went wrong:
//
//	exit 0 = all good
//	exit 1 = one or more targets returned errors
//	exit 2 = can't connect to relay
//	exit 3 = bad arguments / missing config
//	exit 4 = unexpected internal error
const (
	ExitSuccess     = 0
	ExitExecError   = 1
	ExitRelayError  = 2
	ExitConfigError = 3
	ExitInternal    = 4
)

// classifyError maps common error messages to exit codes.
func classifyError(err error) int {
	if err == nil {
		return ExitSuccess
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "relay secret"), strings.Contains(msg, "authentication required"):
		return ExitConfigError
	case strings.Contains(msg, "connect to relay"),
		strings.Contains(msg, "connection"),
		strings.Contains(msg, "timed out waiting"):
		return ExitRelayError
	case strings.Contains(msg, "unknown target"),
		strings.Contains(msg, "not found"),
		strings.Contains(msg, "required"),
		strings.Contains(msg, "already exists"),
		strings.Contains(msg, "not configured"),
		strings.Contains(msg, "unknown command"):
		return ExitConfigError
	default:
		return ExitExecError
	}
}

// A signal or an out-of-range code must not wrap to a successful shell status.
func commandExit(result *Message) int {
	if result == nil {
		return ExitExecError
	}
	if result.ExitCode > 0 && result.ExitCode <= 255 {
		return result.ExitCode
	}
	if result.ExitCode != 0 || result.Error != "" || result.OK == nil || !*result.OK {
		return ExitExecError
	}
	return ExitSuccess
}

// multiExecExit determines exit code from a multi-target result.
func multiExecExit(result *Message) int {
	if result == nil || result.Results == nil {
		return ExitRelayError
	}
	for _, r := range result.Results {
		if commandExit(r) != ExitSuccess {
			return ExitExecError
		}
	}
	return ExitSuccess
}
