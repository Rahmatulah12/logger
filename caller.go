package logger

import (
	"runtime"
	"strings"
)

// GetCaller returns the name of the function that invoked the caller of this function.
func getCaller() string {
	pc, _, _, _ := runtime.Caller(2)
	callerFuncName := callerFuncName(runtime.FuncForPC(pc))
	return callerName(callerFuncName)
}

func callerFuncName(f *runtime.Func) string {
	if nil == f {
		return ""
	}
	return f.Name()
}

func callerName(funcName string) string {
	if len(funcName) == 0 {
		return ""
	}
	callerNames := strings.Split(funcName, ".")
	return callerNames[len(callerNames)-1]
}
