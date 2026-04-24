package vm

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	_1k = 1024
	_1m = 1024 * _1k
	_1g = 1024 * _1m
)

type Options struct {
	Xss             string
	Xjre            string
	MainClass       string
	AbsJavaHome     string
	AbsJreLib       string
	ThreadStackSize int
}

func (options *Options) Init() {
	options.AbsJavaHome = getJavaHome(options.Xjre)
	options.AbsJreLib = filepath.Join(options.AbsJavaHome, "lib")
	options.ThreadStackSize = parseXss(options.Xss)
}

func getJavaHome(jreDir string) string {
	jh := "./jre"
	if jreDir != "" {
		jh = jreDir
	}

	absJh, err := filepath.Abs(jh)
	if err != nil {
		panic(err)
	}
	if strings.Contains(absJh, "jre") {
		return absJh
	}

	return filepath.Join(absJh, "jre")
}

func parseXss(size string) int {
	if size == "" {
		return 16 * _1k
	}
	switch size[len(size)-1] {
	case 'g', 'G':
		ret := parseInt(size[:len(size)-1])
		return ret * _1g
	case 'm', 'M':
		ret := parseInt(size[:len(size)-1])
		return ret * _1m
	case 'k', 'K':
		ret := parseInt(size[:len(size)-1])
		return ret * _1k
	default:
		return parseInt(size)
	}
}

func parseInt(size string) int {
	i, err := strconv.Atoi(size)
	if err != nil {
		panic(errors.New("invalid thread stack size: " + size))
	}
	return i
}
