package formatter

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Result struct {
	Code    string
	Success bool
	Errors  []string
}

func Format(code string) *Result {
	formatted, err := format.Source([]byte(code))
	if err != nil {
		return &Result{
			Code:    code,
			Success: false,
			Errors:  []string{fmt.Sprintf("go format error: %v", err)},
		}
	}
	return &Result{
		Code:    string(formatted),
		Success: true,
	}
}

func FormatGoFmt(code string) *Result {
	cmd := exec.Command("go", "fmt")
	cmd.Stdin = strings.NewReader(code)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		r := Format(code)
		if r.Success {
			return r
		}
		return &Result{
			Code:    code,
			Success: false,
			Errors:  []string{fmt.Sprintf("go fmt failed: %v\n%s", err, stderr.String())},
		}
	}

	return &Result{
		Code:    out.String(),
		Success: true,
	}
}

func FormatWithFixup(code string) *Result {
	result := Format(code)
	if result.Success {
		return result
	}

	fixed := fixupCode(code)
	result = Format(fixed)
	if result.Success {
		return result
	}

	return &Result{
		Code:    fixed,
		Success: false,
		Errors:  result.Errors,
	}
}

type CompileResult struct {
	Formatted string
	Compiles  bool
	Errors    []string
}

func FormatAndCompile(code string) *CompileResult {
	fmtResult := Format(code)
	if !fmtResult.Success {
		fmtResult = FormatWithFixup(code)
	}

	dir, err := os.MkdirTemp("", "codestry-verify-*")
	if err != nil {
		return &CompileResult{
			Formatted: fmtResult.Code,
			Compiles:  false,
			Errors:    []string{fmt.Sprintf("temp dir: %v", err)},
		}
	}
	defer os.RemoveAll(dir)

	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/codestry/codestry"), 0644); err != nil {
		return &CompileResult{
			Formatted: fmtResult.Code,
			Compiles:  false,
			Errors:    []string{fmt.Sprintf("write go.mod: %v", err)},
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(fmtResult.Code), 0644); err != nil {
		return &CompileResult{
			Formatted: fmtResult.Code,
			Compiles:  false,
			Errors:    []string{fmt.Sprintf("write main.go: %v", err)},
		}
	}

	cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "out"), ".")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		compileErrors := parseCompileErrors(stderr.String())
		return &CompileResult{
			Formatted: fmtResult.Code,
			Compiles:  false,
			Errors:    compileErrors,
		}
	}

	return &CompileResult{
		Formatted: fmtResult.Code,
		Compiles:  true,
	}
}

func parseCompileErrors(stderr string) []string {
	var out []string
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if idx := strings.Index(line, ":"); idx >= 0 {
			parts := strings.SplitN(line, ":", 4)
			if len(parts) >= 3 {
				msg := strings.TrimSpace(parts[len(parts)-1])
				if msg != "" {
					out = append(out, msg)
					continue
				}
			}
		}
		out = append(out, line)
	}
	return out
}

func fixupCode(code string) string {
	lines := strings.Split(code, "\n")
	var fixed []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "var ") && !strings.Contains(trimmed, "=") {
			if strings.HasSuffix(trimmed, "int") || strings.HasSuffix(trimmed, "string") ||
				strings.HasSuffix(trimmed, "bool") || strings.HasSuffix(trimmed, "float64") {
				fixed = append(fixed, line)
				continue
			}
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				varName := strings.TrimRight(parts[1], ",")
				line = fmt.Sprintf("var %s int", varName)
			}
		}
		fixed = append(fixed, line)
	}

	return strings.Join(fixed, "\n")
}
