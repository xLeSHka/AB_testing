// scripts/coverage_summary.go
//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type groupStat struct {
	covered int
	total   int
}

func main() {
	file, err := os.Open("coverage.out")
	if err != nil {
		fmt.Fprintf(os.Stderr, "не удалось открыть coverage.out: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// Группы и их префиксы
	groups := []string{
		"application/services",
		"application/mappers",
		"domain/entities",
		"infra/postgres",
		"infra/redis",
		"infra/clickhouse",
		"infra/kafka",
		"infra/notifications",
		"infra/server",
		"transport/api/handlers",
		"transport/api/middlewares",
		"transport/api/dto",
	}

	stats := make(map[string]*groupStat)
	for _, g := range groups {
		stats[g] = &groupStat{}
	}
	other := &groupStat{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "mode:") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) != 3 {
			continue
		}

		stmts, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}
		count, err := strconv.Atoi(parts[2])
		if err != nil {
			continue
		}

		matched := false
		for _, g := range groups {
			if strings.Contains(parts[0], g) {
				stats[g].total += stmts
				if count > 0 {
					stats[g].covered += stmts
				}
				matched = true
				break
			}
		}
		if !matched {
			other.total += stmts
			if count > 0 {
				other.covered += stmts
			}
		}
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════╦═══════════╦══════════╦══════════╗")
	fmt.Println("║ Пакет                                        ║  Строк    ║ Покрыто  ║    %     ║")
	fmt.Println("╠══════════════════════════════════════════════╬═══════════╬══════════╬══════════╣")

	totalAll := 0
	coveredAll := 0

	for _, g := range groups {
		s := stats[g]
		if s.total == 0 {
			continue
		}
		pct := float64(s.covered) / float64(s.total) * 100
		totalAll += s.total
		coveredAll += s.covered

		color := "\033[31m"
		if pct >= 80 {
			color = "\033[32m"
		} else if pct >= 50 {
			color = "\033[33m"
		}
		reset := "\033[0m"

		fmt.Printf("║ %-44s ║ %9d ║ %8d ║ %s%7.1f%%%s ║\n",
			g, s.total, s.covered, color, pct, reset)
	}

	fmt.Println("╠══════════════════════════════════════════════╬═══════════╬══════════╬══════════╣")

	totalPct := 0.0
	if totalAll > 0 {
		totalPct = float64(coveredAll) / float64(totalAll) * 100
	}
	fmt.Printf("║ %-44s ║ %9d ║ %8d ║ %7.1f%% ║\n",
		"ИТОГО", totalAll, coveredAll, totalPct)
	fmt.Println("╚══════════════════════════════════════════════╩═══════════╩══════════╩══════════╝")
	fmt.Println()
}
