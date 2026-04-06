package sheets

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

var readBuildInfo = debug.ReadBuildInfo

const helpText = `Explore and edit Supabase tables in your terminal.

USAGE
  sheets
      Connect to Supabase using environment variables.

OPTIONS
  -h, --help
      Show this help message.

  -v, --version
      Show the current version.

ENVIRONMENT
  SUPABASE_PROJECT_REF
      Your Supabase project reference (required).

  SUPABASE_SERVICE_ROLE_KEY
      Your Supabase service role key (required).

EXAMPLES
  export SUPABASE_PROJECT_REF=abcdefghijklmnop
  export SUPABASE_SERVICE_ROLE_KEY=eyJhbGciOi...
  sheets
`


func maybeHandleTopLevelOption(args []string, stdout io.Writer) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}

	switch args[0] {
	case "-h", "--help":
		_, err := io.WriteString(stdout, helpText)
		return true, err
	case "-v", "--version":
		_, err := fmt.Fprintf(stdout, "sheets %s\n", buildVersion())
		return true, err
	default:
		return false, nil
	}
}

func buildVersion() string {
	info, ok := readBuildInfo()
	if !ok {
		return "dev"
	}

	version := strings.TrimSpace(info.Main.Version)
	if version == "" || version == "(devel)" {
		return "dev"
	}

	return version
}

// loadDotenv reads a .env file and sets any variables not already in the environment.
func loadDotenv() {
	f, err := os.Open(".env")
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		// Strip surrounding quotes
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		// Don't overwrite existing env vars
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}
}

func run(args []string, stdout io.Writer) error {
	if handled, err := maybeHandleTopLevelOption(args, stdout); handled || err != nil {
		return err
	}

	loadDotenv()

	projectRef := os.Getenv("SUPABASE_PROJECT_REF")
	serviceKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")

	if projectRef == "" || serviceKey == "" {
		return fmt.Errorf("SUPABASE_PROJECT_REF and SUPABASE_SERVICE_ROLE_KEY environment variables are required")
	}

	config := newSupabaseConfig(projectRef, serviceKey)
	m := newSupabaseModel(config)

	options := []tea.ProgramOption{tea.WithAltScreen(), tea.WithMouseCellMotion()}
	program := tea.NewProgram(m, options...)
	_, err := program.Run()
	return err
}


func Main(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	if err := run(args, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
