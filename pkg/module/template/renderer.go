package template

import (
	"bytes"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"text/template"
)

// Renderer implements TemplateRenderer interface
type Renderer struct{}

// NewRenderer creates a new template renderer
func NewRenderer() *Renderer {
	return &Renderer{}
}

func buildTemplateData(templatePath string, vars map[string]string) (map[string]string, error) {
	absPath, err := filepath.Abs(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for %s: %w", templatePath, err)
	}

	hostname, _ := os.Hostname()
	homeDir, _ := os.UserHomeDir()
	username := os.Getenv("USER")
	if u, err := user.Current(); err == nil && u.Username != "" {
		username = u.Username
	}

	// Built-in variables have lower precedence than DotRoot vars.
	templateVars := map[string]string{
		"OS":       runtime.GOOS,
		"Arch":     runtime.GOARCH,
		"Hostname": hostname,
		"Username": username,
		"HomeDir":  homeDir,
	}
	for k, v := range vars {
		templateVars[k] = v
	}
	templateVars["ORIGINAL_FILE_PATH"] = fmt.Sprintf("Original file: %s", absPath)
	return templateVars, nil
}

func parseAndExecute(templateContent []byte, templateVars map[string]string) ([]byte, error) {
	tmpl, err := template.New("template").
		Funcs(template.FuncMap{"env": os.Getenv}).
		Option("missingkey=error").
		Parse(string(templateContent))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, templateVars); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Render renders a Go text template file using the provided variables
func (r *Renderer) Render(templatePath string, vars map[string]string) ([]byte, error) {
	templateContent, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file %s: %w", templatePath, err)
	}

	templateVars, err := buildTemplateData(templatePath, vars)
	if err != nil {
		return nil, err
	}

	out, err := parseAndExecute(templateContent, templateVars)
	if err != nil {
		return nil, fmt.Errorf("failed to execute template %s: %w", templatePath, err)
	}
	return out, nil
}

// Validate validates a template file syntax and required variables
func (r *Renderer) Validate(templatePath string, vars map[string]string) error {
	templateContent, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read template file %s: %w", templatePath, err)
	}

	templateVars, err := buildTemplateData(templatePath, vars)
	if err != nil {
		return err
	}

	if _, err := parseAndExecute(templateContent, templateVars); err != nil {
		return fmt.Errorf("template validation error in %s: %w", templatePath, err)
	}
	return nil
}
