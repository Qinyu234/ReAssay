package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func CRAP(cc int, coverage float64) float64 {
	if math.IsNaN(coverage) {
		coverage = 0
	}
	if coverage < 0 {
		coverage = 0
	}
	if coverage > 1 {
		coverage = 1
	}
	gap := 1 - coverage
	n := float64(cc)
	return n*n*gap*gap*gap + n
}

type CoverageBlock struct {
	StartLine int `json:"start_line"`
	EndLine   int `json:"end_line"`
	NumStmt   int `json:"num_stmt"`
	Count     int `json:"count"`
}

type Coverage map[string][]CoverageBlock

func ParseCoverage(r io.Reader) (Coverage, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	cov := Coverage{}
	merged := map[string]map[string]int{}

	lineNo := 0
	sawMode := false
	for scanner.Scan() {
		lineNo++
		line := strings.TrimRight(scanner.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !sawMode {
			if !strings.HasPrefix(line, "mode:") {
				return nil, fmt.Errorf("coverage line %d: expected 'mode:' header, got %q", lineNo, line)
			}
			if strings.TrimSpace(strings.TrimPrefix(line, "mode:")) == "" {
				return nil, fmt.Errorf("coverage line %d: empty mode", lineNo)
			}
			sawMode = true
			continue
		}

		name, block, err := parseCoverageLine(line)
		if err != nil {
			return nil, fmt.Errorf("coverage line %d: %w", lineNo, err)
		}

		key := blockMergeKey(block)
		if merged[name] == nil {
			merged[name] = map[string]int{}
		}
		if idx, dup := merged[name][key]; dup {
			if block.Count > cov[name][idx].Count {
				cov[name][idx].Count = block.Count
			}
			continue
		}
		merged[name][key] = len(cov[name])
		cov[name] = append(cov[name], block)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read coverage: %w", err)
	}
	if !sawMode {
		return nil, fmt.Errorf("empty coverage profile: missing 'mode:' header")
	}
	return cov, nil
}

func blockMergeKey(b CoverageBlock) string {
	return strconv.Itoa(b.StartLine) + ":" + strconv.Itoa(b.EndLine) + ":" + strconv.Itoa(b.NumStmt)
}

func parseCoverageLine(line string) (string, CoverageBlock, error) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return "", CoverageBlock{}, fmt.Errorf("expected 'name:pos,pos numStmt count', got %q", line)
	}
	nameAndPos, numStmtStr, countStr := fields[0], fields[1], fields[2]

	colon := strings.LastIndexByte(nameAndPos, ':')
	if colon < 0 {
		return "", CoverageBlock{}, fmt.Errorf("no ':' separating file name from position in %q", nameAndPos)
	}
	name := nameAndPos[:colon]
	pos := nameAndPos[colon+1:]
	if name == "" {
		return "", CoverageBlock{}, fmt.Errorf("empty file name in %q", nameAndPos)
	}
	name = strings.ReplaceAll(name, `\`, "/")

	comma := strings.IndexByte(pos, ',')
	if comma < 0 {
		return "", CoverageBlock{}, fmt.Errorf("no ',' in position %q", pos)
	}
	startLine, err := parseLineCol(pos[:comma])
	if err != nil {
		return "", CoverageBlock{}, fmt.Errorf("bad start position %q: %w", pos[:comma], err)
	}
	endLine, err := parseLineCol(pos[comma+1:])
	if err != nil {
		return "", CoverageBlock{}, fmt.Errorf("bad end position %q: %w", pos[comma+1:], err)
	}

	numStmt, err := strconv.Atoi(numStmtStr)
	if err != nil || numStmt < 0 {
		return "", CoverageBlock{}, fmt.Errorf("bad statement count %q", numStmtStr)
	}
	count, err := strconv.Atoi(countStr)
	if err != nil || count < 0 {
		return "", CoverageBlock{}, fmt.Errorf("bad hit count %q", countStr)
	}

	return name, CoverageBlock{
		StartLine: startLine,
		EndLine:   endLine,
		NumStmt:   numStmt,
		Count:     count,
	}, nil
}

func parseLineCol(s string) (int, error) {
	dot := strings.IndexByte(s, '.')
	if dot < 0 {
		return 0, fmt.Errorf("no '.' in line.col %q", s)
	}
	line, err := strconv.Atoi(s[:dot])
	if err != nil {
		return 0, fmt.Errorf("bad line number %q", s[:dot])
	}
	col, err := strconv.Atoi(s[dot+1:])
	if err != nil {
		return 0, fmt.Errorf("bad column number %q", s[dot+1:])
	}
	if line < 0 || col < 0 {
		return 0, fmt.Errorf("negative line/column in %q", s)
	}
	return line, nil
}

func LoadCoverage(path string) (Coverage, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseCoverage(f)
}

func FuncCoverage(cov Coverage, pkg, file string, startLine, endLine int) (covered, total int, found bool) {
	if cov == nil {
		return 0, 0, false
	}
	blocks, ok := cov[coverageKey(pkg, file)]
	if !ok {
		want := normalizeCoverageKey(coverageKey(pkg, file))
		for k, v := range cov {
			if normalizeCoverageKey(k) == want {
				blocks = v
				ok = true
				break
			}
		}
	}
	if !ok {
		return 0, 0, false
	}
	for _, b := range blocks {
		if !blockInRange(b, startLine, endLine) {
			continue
		}
		total += b.NumStmt
		if b.Count > 0 {
			covered += b.NumStmt
		}
	}
	if total == 0 {
		return 0, 0, false
	}
	return covered, total, true
}

func blockInRange(b CoverageBlock, startLine, endLine int) bool {
	return b.StartLine >= startLine && b.StartLine <= endLine
}

func coverageKey(pkg, file string) string {
	return pkg + "/" + file
}

func normalizeCoverageKey(k string) string {
	return strings.ReplaceAll(k, `\`, "/")
}

type Row struct {
	Function

	Covered    int     `json:"covered"`
	Total      int     `json:"total"`
	HasCov     bool    `json:"has_cov"`
	Coverage   float64 `json:"coverage"`
	CRAP       float64 `json:"crap"`
	Threshold  float64 `json:"threshold"`
	OverBudget bool    `json:"over_budget"`
}

func BuildRows(funcs []Function, cov Coverage, thresholdFor func(pkg string) float64) []Row {
	rows := make([]Row, 0, len(funcs))
	for _, f := range funcs {
		covered, total, found := FuncCoverage(cov, f.Package, f.File, f.Line, f.EndLine)
		coverage := 0.0
		if total > 0 {
			coverage = float64(covered) / float64(total)
		}
		crap := CRAP(f.CC, coverage)
		threshold := 0.0
		if thresholdFor != nil {
			threshold = thresholdFor(f.Package)
		}
		rows = append(rows, Row{
			Function:   f,
			Covered:    covered,
			Total:      total,
			HasCov:     found,
			Coverage:   coverage,
			CRAP:       crap,
			Threshold:  threshold,
			OverBudget: crap > threshold,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].CRAP > rows[j].CRAP })
	return rows
}
