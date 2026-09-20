package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprintln(os.Stderr, "usage: gradeavg grades.csv --weights w.json")
			return
		}
		fmt.Fprintln(os.Stderr, "gradeavg:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	csvPath, weightsPath, err := parseArgs(args)
	if err != nil {
		return err
	}
	weights, err := LoadWeights(weightsPath)
	if err != nil {
		return err
	}
	grades, err := LoadGrades(csvPath)
	if err != nil {
		return err
	}
	averages, err := WeightedAverages(grades, weights)
	if err != nil {
		return err
	}
	return PrintAverages(stdout, averages)
}

var errHelp = errors.New("help requested")

func parseArgs(args []string) (string, string, error) {
	var csvPath, weightsPath string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--weights":
			if i+1 >= len(args) {
				return "", "", errors.New("--weights needs a path")
			}
			i++
			weightsPath = args[i]
		case strings.HasPrefix(arg, "--weights="):
			weightsPath = strings.TrimPrefix(arg, "--weights=")
			if weightsPath == "" {
				return "", "", errors.New("--weights needs a path")
			}
		case arg == "-h" || arg == "--help":
			return "", "", errHelp
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("unknown option %s", arg)
		default:
			if csvPath != "" {
				return "", "", errors.New("expected exactly one grades CSV")
			}
			csvPath = arg
		}
	}
	if csvPath == "" {
		return "", "", errors.New("missing grades CSV")
	}
	if weightsPath == "" {
		return "", "", errors.New("missing --weights")
	}
	return csvPath, weightsPath, nil
}
