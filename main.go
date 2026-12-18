package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printResult(res Result) {
	fmt.Printf("dish: %s\n", res.Dish)
	for i, w := range res.Wines {
		decant := ""
		if w.DecantMin > 0 {
			decant = fmt.Sprintf(" · decant %d min", w.DecantMin)
		}
		fmt.Printf("%d. %-22s %-10s %3d/100 · serve %s · %s glass%s\n",
			i+1, w.Name, w.Style, w.Score, w.ServeC, w.Glass, decant)
		for _, r := range w.Reasons {
			fmt.Printf("     - %s\n", r)
		}
	}
	fmt.Println("note: wine contains alcohol — drink responsibly, never drink and drive.")
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1924 " + version)
	case "demo":
		fmt.Println("ARA 1924 — Wine Pairing Notebook (demo, 2026-12-18)")
		res, err := Analyze(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "pair":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1924 pair exemplo/vinhos.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req Request
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := Analyze(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := Analyze(DemoRequest())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("grafico written to " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1924 [demo|pair <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
