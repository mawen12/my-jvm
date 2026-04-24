package main

import (
	"flag"

	"github.com/mawen12/my-jvm/vm"
)

func main() {
	options, args := parseOptions()

	startJvm(options, args)
}

func parseOptions() (*vm.Options, []string) {
	options := &vm.Options{}
	flag.StringVar(&options.Xss, "Xss", "", "Sets the thread stack size")
	flag.StringVar(&options.Xjre, "Xjre", "", "Specifies JRE path.")
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		options.MainClass = args[0]
		args = args[1:]
	}

	return options, args
}

func startJvm(opts *vm.Options, args []string) {

}

func createMainThread(opts *vm.Options, args []string) {
	
}
