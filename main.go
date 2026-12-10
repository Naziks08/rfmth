package main

import (
	"os"

	"github.com/Naziks08/rfmth/analyzer/cli"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/footballgoals"
)

type footballGoalsSource struct{}

func (footballGoalsSource) Generate(count int, competition string) ([]int, error) {
	return footballgoals.Generate(count, competition)
}

func (footballGoalsSource) GenerateWithSeed(count int, competition string, seed int64) ([]int, error) {
	return footballgoals.GenerateWithSeed(count, competition, seed)
}

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, footballGoalsSource{}))
}
