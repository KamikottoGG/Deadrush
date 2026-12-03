package main

import (
	cmdHelp "deadrush/cmd/help"
	a "deadrush/internal/args"
	"deadrush/internal/parser"
	"net/http"

	"fmt"

	"os"
)

func main() {

	args, err := a.GetArgs(os.Args)

	if err != nil {
		fmt.Println(err)
		return
	}

	if args.HelpMode {
		cmdHelp.Run()
		return
	}

	c := http.Client{
		Timeout: args.Timeout,
	}

	parsed := parser.ConcurrentParse(func() []string {
		s := make([]string, 0)

		for _, v := range args.Links {
			s = append(s, v.String())
		}

		return s
	}(), args.MaxWorkers, &c)

	if args.OneFile {
		if err := parser.SaveParsedFile(parsed, args.OutputDirPath); err != nil {
			fmt.Println(err)
			return
		}
		return
	}

	if err := parser.SaveParsedFiles(parsed, args.OutputDirPath); err != nil {
		fmt.Println(err)
		return
	}

}
