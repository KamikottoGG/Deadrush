package args

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	HelpFlag      = "--help"
	LinksFlag     = "--links"
	OutputDirFlag = "--output-dir"

	MaxWorkersFlag = "--max-workers"
	TimeoutFlag    = "--timeout"
	OneFileFlag    = "--one-file"
)

func validateURL() {

}

func getLinks(args []string) ([]*url.URL, error) {

	var links []*url.URL

	needStoreLink := false

	for _, arg := range args {

		if arg == LinksFlag {
			needStoreLink = true
			continue
		}

		if strings.HasPrefix(arg, "--") {
			break
		}

		if !needStoreLink {
			continue
		}

		u, err := url.ParseRequestURI(arg)

		if err != nil {
			return nil, fmt.Errorf("invalid link URL was present: %w", err)
		}

		links = append(links, u)
	}

	if len(links) == 0 {
		return nil, fmt.Errorf("no link URL was present")
	}

	return links, nil
}

func hasArg(args []string, arg string) bool {
	return slices.Contains(args, arg)
}

func getValue(args []string, arg string) string {
	index := slices.Index(args, arg)

	if index == -1 {
		return ""
	}

	return args[index+1]
}

func getOutputDir(args []string) (string, error) {

	v := getValue(args, OutputDirFlag)

	if v == "" {
		return "", fmt.Errorf("invalid output dir provided")
	}

	return v, nil

}

func getMaxWorkers(args []string) (int, error) {
	v := getValue(args, MaxWorkersFlag)

	if v == "" {
		return 10, nil
	}

	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid max workers provided: %w", err)
	}

	return n, nil
}

func getMaxTimeout(args []string) (int, error) {
	v := getValue(args, TimeoutFlag)

	if v == "" {
		return 10, nil
	}

	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid timeout provided: %w", err)
	}

	return n, nil
}

func GetArgs(args []string) (Args, error) {

	if hasArg(args, HelpFlag) {
		return Args{
			HelpMode: true,
		}, nil
	}

	links, err := getLinks(args)
	if err != nil {
		return Args{}, err
	}

	outputDir, err := getOutputDir(args)
	if err != nil {
		return Args{}, err
	}

	maxWorkers, err := getMaxWorkers(args)
	if err != nil {
		return Args{}, err
	}
	timeout, err := getMaxTimeout(args)
	if err != nil {
		return Args{}, err
	}

	return Args{
		Links:         links,
		OutputDirPath: outputDir,

		MaxWorkers: maxWorkers,
		Timeout:    time.Duration(timeout) * time.Second,
		OneFile:    hasArg(args, OneFileFlag),
	}, nil

}
