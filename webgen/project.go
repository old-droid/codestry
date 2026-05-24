package webgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/codestry/codestry/ir"
)

type Route struct {
	Method  string
	Path    string
	Handler string
	BlockID string
}

type ProjectConfig struct {
	Name      string
	Port      int
	Dir       string
	Router    string
	UseCORS   bool
	CORSOrigin string
	StaticDirs map[string]string
	Routes    []Route
}

type ProjectGenerator struct {
	program *ir.Program
	config  ProjectConfig
}

func New(prog *ir.Program) *ProjectGenerator {
	cfg := ProjectConfig{
		Name:       prog.Project.Name,
		Port:       8080,
		Router:     "net/http",
		UseCORS:    false,
		StaticDirs: make(map[string]string),
	}
	return &ProjectGenerator{program: prog, config: cfg}
}

func (g *ProjectGenerator) Analyze() {
	for _, b := range g.program.Blocks {
		switch b.Type {
		case ir.BlockWebRouteGet:
			path, _ := b.Params["path"].(string)
			g.config.Routes = append(g.config.Routes, Route{
				Method: "GET", Path: path, Handler: g.handlerName(path, "GET"), BlockID: b.ID,
			})
		case ir.BlockWebRoutePost:
			path, _ := b.Params["path"].(string)
			g.config.Routes = append(g.config.Routes, Route{
				Method: "POST", Path: path, Handler: g.handlerName(path, "POST"), BlockID: b.ID,
			})
		case ir.BlockWebRoutePut:
			path, _ := b.Params["path"].(string)
			g.config.Routes = append(g.config.Routes, Route{
				Method: "PUT", Path: path, Handler: g.handlerName(path, "PUT"), BlockID: b.ID,
			})
		case ir.BlockWebRouteDelete:
			path, _ := b.Params["path"].(string)
			g.config.Routes = append(g.config.Routes, Route{
				Method: "DELETE", Path: path, Handler: g.handlerName(path, "DELETE"), BlockID: b.ID,
			})
		case ir.BlockWebStartServer:
			if port, ok := b.Params["port"].(float64); ok {
				g.config.Port = int(port)
			}
		case ir.BlockWebCORS:
			g.config.UseCORS = true
			if origin, ok := b.Params["origin"].(string); ok {
				g.config.CORSOrigin = origin
			}
		case ir.BlockWebServeStatic:
			if dir, ok := b.Params["dir"].(string); ok {
				if path, ok := b.Params["path"].(string); ok {
					g.config.StaticDirs[path] = dir
				}
			}
		}
	}
}

func (g *ProjectGenerator) handlerName(path, method string) string {
	name := strings.Trim(path, "/")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, ":", "")
	name = strings.ReplaceAll(name, "-", "_")
	if name == "" {
		name = "root"
	}
	return fmt.Sprintf("handle%s%s", toTitle(strings.ToLower(method)), toTitle(name))
}

func toTitle(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

func (g *ProjectGenerator) Generate(dir string) error {
	g.config.Dir = dir
	g.Analyze()

	dirs := []string{
		filepath.Join(dir, "handlers"),
		filepath.Join(dir, "models"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("mkdir %s: %w", d, err)
		}
	}

	if err := g.writeMainGo(); err != nil {
		return err
	}
	if err := g.writeHandlers(); err != nil {
		return err
	}
	if err := g.writeModels(); err != nil {
		return err
	}
	if err := g.writeGoMod(); err != nil {
		return err
	}
	if err := g.writeIR(); err != nil {
		return err
	}
	if err := g.writeDockerfile(); err != nil {
		return err
	}

	return nil
}

func (g *ProjectGenerator) writeMainGo() error {
	var sb strings.Builder

	sb.WriteString("package main\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"fmt\"\n")
	sb.WriteString("\t\"log\"\n")
	sb.WriteString("\t\"net/http\"\n")
	sb.WriteString("\t\"os\"\n")
	if g.config.UseCORS {
		sb.WriteString("\t\"strings\"\n")
	}
	sb.WriteString("\n")
	sb.WriteString("\t\"" + g.config.Name + "/handlers\"\n")
	sb.WriteString("\t\"" + g.config.Name + "/models\"\n")
	sb.WriteString(")\n\n")

	if g.config.UseCORS {
		sb.WriteString("func corsMiddleware(next http.Handler) http.Handler {\n")
		sb.WriteString("\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n")
		origin := g.config.CORSOrigin
		if origin == "" || origin == "*" {
			sb.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Origin\", \"*\")\n")
		} else {
			sb.WriteString(fmt.Sprintf("\t\tw.Header().Set(\"Access-Control-Allow-Origin\", \"%s\")\n", origin))
		}
		sb.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Methods\", \"GET, POST, PUT, DELETE, OPTIONS\")\n")
		sb.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Headers\", \"Content-Type, Authorization\")\n")
		sb.WriteString("\t\tif r.Method == \"OPTIONS\" {\n")
		sb.WriteString("\t\t\tw.WriteHeader(http.StatusOK)\n")
		sb.WriteString("\t\t\treturn\n")
		sb.WriteString("\t\t}\n")
		sb.WriteString("\t\tnext.ServeHTTP(w, r)\n")
		sb.WriteString("\t})\n")
		sb.WriteString("}\n\n")
	}

	sb.WriteString("func main() {\n")
	sb.WriteString("\tport := os.Getenv(\"PORT\")\n")
	sb.WriteString("\tif port == \"\" {\n")
	sb.WriteString(fmt.Sprintf("\t\tport = \"%d\"\n", g.config.Port))
	sb.WriteString("\t}\n\n")

	sb.WriteString("\tmux := http.NewServeMux()\n\n")

	for path, dir := range g.config.StaticDirs {
		sb.WriteString(fmt.Sprintf("\tfs := http.FileServer(http.Dir(\"%s\"))\n", dir))
		sb.WriteString(fmt.Sprintf("\tmux.Handle(\"%s\", http.StripPrefix(\"%s\", fs))\n\n", path, path))
	}

	for _, route := range g.config.Routes {
		sb.WriteString(fmt.Sprintf("\tmux.HandleFunc(\"%s %s\", handlers.%s)\n",
			route.Method, route.Path, route.Handler))
	}

	sb.WriteString("\n")

	if g.config.UseCORS {
		sb.WriteString("\thandler := corsMiddleware(mux)\n")
	} else {
		sb.WriteString("\thandler := mux\n")
	}

	sb.WriteString(fmt.Sprintf("\taddr := \":\" + port\n"))
	sb.WriteString("\tlog.Printf(\"Starting server on %%s\", addr)\n")
	sb.WriteString("\tif err := http.ListenAndServe(addr, handler); err != nil {\n")
	sb.WriteString("\t\tlog.Fatalf(\"Server failed: %%v\", err)\n")
	sb.WriteString("\t}\n")
	sb.WriteString("}\n")

	return os.WriteFile(filepath.Join(g.config.Dir, "main.go"), []byte(sb.String()), 0644)
}

func (g *ProjectGenerator) writeHandlers() error {
	var sb strings.Builder

	sb.WriteString("package handlers\n\n")
	sb.WriteString("import (\n")
	sb.WriteString("\t\"encoding/json\"\n")
	sb.WriteString("\t\"log\"\n")
	sb.WriteString("\t\"net/http\"\n")
	sb.WriteString(")\n\n")

	for _, route := range g.config.Routes {
		sb.WriteString(fmt.Sprintf("func %s(w http.ResponseWriter, r *http.Request) {\n", route.Handler))
		sb.WriteString("\tw.Header().Set(\"Content-Type\", \"application/json\")\n")

		block := g.program.FindBlock(route.BlockID)
		if block != nil {
			nextID := block.Next
			hasJSON := false
			hasStatus := false

			for nextID != "" {
				nextBlock := g.program.FindBlock(nextID)
				if nextBlock == nil {
					break
				}
				switch nextBlock.Type {
				case ir.BlockWebSendJSON:
					data, _ := nextBlock.Params["data"].(string)
					sb.WriteString(fmt.Sprintf("\tjson.NewEncoder(w).Encode(%s)\n", g.safeJSON(data)))
					hasJSON = true
				case ir.BlockWebSetStatus:
					if code, ok := nextBlock.Params["code"].(float64); ok {
						sb.WriteString(fmt.Sprintf("\tw.WriteHeader(%d)\n", int(code)))
						hasStatus = true
					}
				case ir.BlockWebSetHeader:
					name, _ := nextBlock.Params["name"].(string)
					val, _ := nextBlock.Params["value"].(string)
					sb.WriteString(fmt.Sprintf("\tw.Header().Set(\"%s\", \"%s\")\n", name, val))
				case ir.BlockWebReadJSON:
					varName, _ := nextBlock.Params["variable"].(string)
					sb.WriteString("\tvar data interface{}\n")
					sb.WriteString("\tif err := json.NewDecoder(r.Body).Decode(&data); err != nil {\n")
					sb.WriteString("\t\thttp.Error(w, \"Bad request\", http.StatusBadRequest)\n")
					sb.WriteString("\t\treturn\n")
					sb.WriteString("\t}\n")
					sb.WriteString(fmt.Sprintf("\tlog.Printf(\"Received: %%+v\", data)\n"))
					_ = varName
				case ir.BlockWebDBQuery:
					sql, _ := nextBlock.Params["sql"].(string)
					sb.WriteString(fmt.Sprintf("\t// TODO: execute query: %s\n", sql))
					sb.WriteString("\t// result, err := db.Query(\"" + sql + "\")\n")
				case ir.BlockIOPrint:
					msg, _ := nextBlock.Params["message"].(string)
					sb.WriteString(fmt.Sprintf("\tlog.Printf(\"%s\")\n", msg))
				case ir.BlockIOPrintVariable:
					varName, _ := nextBlock.Params["var"].(string)
					sb.WriteString(fmt.Sprintf("\tlog.Printf(\"%%v\", %s)\n", varName))
				}
				nextID = nextBlock.Next
			}

			if !hasStatus && !hasJSON {
				sb.WriteString("\tw.WriteHeader(http.StatusOK)\n")
				sb.WriteString("\tjson.NewEncoder(w).Encode(map[string]string{\"status\": \"ok\"})\n")
			} else if !hasJSON {
				sb.WriteString("\tjson.NewEncoder(w).Encode(map[string]string{\"status\": \"ok\"})\n")
			}
		} else {
			sb.WriteString("\tw.WriteHeader(http.StatusOK)\n")
			sb.WriteString("\tjson.NewEncoder(w).Encode(map[string]string{\"status\": \"ok\"})\n")
		}

		sb.WriteString("}\n\n")
	}

	return os.WriteFile(filepath.Join(g.config.Dir, "handlers", "api.go"), []byte(sb.String()), 0644)
}

func (g *ProjectGenerator) writeModels() error {
	var sb strings.Builder

	sb.WriteString("package models\n\n")
	sb.WriteString("import \"time\"\n\n")

	modelTypes := g.inferModels()
	if len(modelTypes) == 0 {
		sb.WriteString("// ApiResponse is a generic API response\n")
		sb.WriteString("type ApiResponse struct {\n")
		sb.WriteString("\tStatus  string      `json:\"status\"`\n")
		sb.WriteString("\tMessage string      `json:\"message,omitempty\"`\n")
		sb.WriteString("\tData    interface{} `json:\"data,omitempty\"`\n")
		sb.WriteString("}\n")
	} else {
		for name, fields := range modelTypes {
			sb.WriteString(fmt.Sprintf("type %s struct {\n", name))
			for _, field := range fields {
				sb.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\"`\n", field.Name, field.Type, field.JSONTag))
			}
			sb.WriteString("}\n\n")
		}
	}

	return os.WriteFile(filepath.Join(g.config.Dir, "models", "types.go"), []byte(sb.String()), 0644)
}

type modelField struct {
	Name    string
	Type    string
	JSONTag string
}

func (g *ProjectGenerator) inferModels() map[string][]modelField {
	return map[string][]modelField{
		"Item": {
			{Name: "ID", Type: "int", JSONTag: "id"},
			{Name: "Name", Type: "string", JSONTag: "name"},
			{Name: "CreatedAt", Type: "time.Time", JSONTag: "created_at"},
		},
	}
}

func (g *ProjectGenerator) writeGoMod() error {
	moduleName := g.config.Name
	content := fmt.Sprintf("module %s\n\ngo 1.24\n", moduleName)
	return os.WriteFile(filepath.Join(g.config.Dir, "go.mod"), []byte(content), 0644)
}

func (g *ProjectGenerator) writeIR() error {
	jsonStr, err := g.program.ToJSON()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(g.config.Dir, "codestry.json"), []byte(jsonStr), 0644)
}

func (g *ProjectGenerator) writeDockerfile() error {
	content := fmt.Sprintf(`FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /server .
EXPOSE %d
CMD ["./server"]
`, g.config.Port)

	return os.WriteFile(filepath.Join(g.config.Dir, "Dockerfile"), []byte(content), 0644)
}

func (g *ProjectGenerator) safeJSON(s string) string {
	if s == "" {
		return `map[string]string{"status": "ok"}`
	}
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		return fmt.Sprintf("interface{})(%s)", s)
	}
	return fmt.Sprintf(`"%s"`, s)
}

func (g *ProjectGenerator) GenerateOpenAPI() string {
	var sb strings.Builder
	sb.WriteString(`openapi: "3.0.0"
info:
  title: "` + g.config.Name + `"
  version: "1.0.0"
  description: "Auto-generated by Codestry"
paths:
`)

	for _, route := range g.config.Routes {
		path := route.Path
		method := strings.ToLower(route.Method)
		sb.WriteString(fmt.Sprintf("  %s:\n", path))
		sb.WriteString(fmt.Sprintf("    %s:\n", method))
		sb.WriteString(fmt.Sprintf("      operationId: %s\n", route.Handler))
		sb.WriteString("      responses:\n")
		sb.WriteString("        \"200\":\n")
		sb.WriteString("          description: Successful response\n")
		sb.WriteString("          content:\n")
		sb.WriteString("            application/json:\n")
		sb.WriteString("              schema:\n")
		sb.WriteString("                type: object\n")

		if method == "post" || method == "put" {
			sb.WriteString("      requestBody:\n")
			sb.WriteString("        required: true\n")
			sb.WriteString("        content:\n")
			sb.WriteString("          application/json:\n")
			sb.WriteString("            schema:\n")
			sb.WriteString("              type: object\n")
		}
	}

	return sb.String()
}

func (g *ProjectGenerator) ProjectSummary() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Project: %s\n", g.config.Name))
	sb.WriteString(fmt.Sprintf("Port: %d\n", g.config.Port))
	sb.WriteString(fmt.Sprintf("Router: %s\n", g.config.Router))
	sb.WriteString(fmt.Sprintf("Routes: %d\n", len(g.config.Routes)))
	sb.WriteString(fmt.Sprintf("Static dirs: %d\n", len(g.config.StaticDirs)))
	sb.WriteString(fmt.Sprintf("CORS: %v\n", g.config.UseCORS))
	sb.WriteString("\nRoutes:\n")
	for _, r := range g.config.Routes {
		sb.WriteString(fmt.Sprintf("  %s %s → %s\n", r.Method, r.Path, r.Handler))
	}
	return sb.String()
}
