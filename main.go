package main

// CLI of ARA 1812 Packing List Builder.
//
//   bin/ara1812 demo [--json] [--lang en|pt|es]
//   bin/ara1812 build exemplo/viagem.json [--json]
//   bin/ara1812 grafico [file.svg]
//   bin/ara1812 serve [--porta 18120]
//   bin/ara1812 --version

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const ajuda = `ARA 1812 · Packing List Builder 1.0.0
Suitcase compartments by trip type, weather and duration — local and private.

Usage:
  ./bin/ara1812 demo                        offline demo (fictional beach trip)
  ./bin/ara1812 demo --json                 the same demo as JSON
  ./bin/ara1812 build exemplo/viagem.json   build a list from JSON
  ./bin/ara1812 grafico [out.svg]           chart SVG (stdout if no file)
  ./bin/ara1812 serve                       page at http://127.0.0.1:18120/
  ./bin/ara1812 --version                   version
  --lang en|pt|es                           demo/report title language

Input JSON: {tripType: beach|business|hiking|city|ski, days, tempMinC,
  tempMaxC, rainChancePct, laundry, carryOnOnly}
`

func opt(args []string, name string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func has(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func printResult(r Result, lang string, asJSON bool) {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
		return
	}
	fmt.Print(Report(r, lang))
}

func run(args []string) int {
	lang := opt(args, "--lang")
	if lang == "" {
		lang = "en"
	}
	if lang != "en" && lang != "pt" && lang != "es" {
		fmt.Fprintln(os.Stderr, "error: --lang must be en, pt or es")
		return 1
	}
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	rest := []string{}
	if len(args) > 1 {
		rest = args[1:]
	}
	switch cmd {
	case "--version", "-v", "version":
		fmt.Println("ara1812 " + versao)
	case "help", "--help", "-h":
		fmt.Print(ajuda)
	case "demo":
		printResult(Demo(), lang, has(rest, "--json"))
	case "build", "montar":
		file := ""
		for _, a := range rest {
			if len(a) > 0 && a[0] != '-' && a != lang {
				file = a
				break
			}
		}
		if file == "" {
			fmt.Fprintln(os.Stderr, "usage: ara1812 build <trip.json> [--json]")
			return 2
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		var in TripInput
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error: invalid JSON:", err)
			return 1
		}
		res, err := BuildList(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
		printResult(res, lang, has(rest, "--json"))
	case "grafico":
		svg := GraficoSVG(Demo())
		file := ""
		for _, a := range rest {
			if len(a) > 0 && a[0] != '-' {
				file = a
				break
			}
		}
		if file != "" {
			if err := os.WriteFile(file, []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				return 1
			}
			fmt.Println("wrote", file)
		} else {
			fmt.Print(svg)
		}
	case "serve":
		porta := portaPadrao
		if p := opt(rest, "--porta"); p != "" {
			var v int
			if _, err := fmt.Sscanf(p, "%d", &v); err != nil || v < 1 || v > 65535 {
				fmt.Fprintln(os.Stderr, "error: --porta must be an integer 1..65535")
				return 1
			}
			porta = v
		}
		addr := fmt.Sprintf("127.0.0.1:%d", porta)
		fmt.Printf("ARA 1812 Packing List Builder %s at http://%s/ (local only)\n", versao, addr)
		if err := http.ListenAndServe(addr, handler()); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", cmd, ajuda)
		return 2
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:])) }
