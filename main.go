package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/ryancragun/gh-luaexpr/lexer"
	"github.com/ryancragun/gh-luaexpr/parser"
	"github.com/ryancragun/gh-luaexpr/translator"
)

const version = "1.0.0"

func main() {
	// Parse command-line arguments
	args := os.Args[1:]

	// Handle flags
	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	for i, arg := range args {
		switch arg {
		case "-h", "--help":
			printHelp()
			os.Exit(0)
		case "-v", "--version":
			fmt.Printf("gh-luaexpr version %s\n", version)
			os.Exit(0)
		case "--debug":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "Error: --debug requires an expression argument")
				os.Exit(1)
			}
			debugMode(args[i+1])
			os.Exit(0)
		}
	}

	// Get the expression (join all args in case it's split)
	expression := strings.Join(args, " ")

	// Validate input
	expression = strings.TrimSpace(expression)
	if expression == "" {
		fmt.Fprintln(os.Stderr, "Error: Expression cannot be empty")
		os.Exit(1)
	}

	// Translate the expression
	result, err := translateExpression(expression)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	// Output the result
	fmt.Println(result)
}

// translateExpression translates a Lua expression to GitHub Actions syntax
func translateExpression(expression string) (string, error) {
	// Create lexer
	l := lexer.New(expression)

	// Create parser
	p := parser.New(l)

	// Parse the expression
	ast, err := p.Parse()
	if err != nil {
		return "", err
	}

	// Translate to GitHub Actions syntax
	result, err := translator.Translate(ast)
	if err != nil {
		return "", err
	}

	return result, nil
}

// debugMode shows tokenization and AST for debugging
func debugMode(expression string) {
	fmt.Println("=== DEBUG MODE ===")
	fmt.Printf("Input: %s\n\n", expression)

	// Tokenization
	fmt.Println("--- Tokens ---")
	l := lexer.New(expression)
	for {
		tok := l.NextToken()
		fmt.Println(tok.String())
		if tok.Type == lexer.EOF {
			break
		}
	}

	// Parsing
	fmt.Println("\n--- AST ---")
	l = lexer.New(expression)
	p := parser.New(l)
	ast, err := p.Parse()
	if err != nil {
		fmt.Printf("Parse Error: %s\n", err.Error())
		return
	}
	fmt.Println(ast.String())

	// Translation
	fmt.Println("\n--- Translation ---")
	result, err := translator.Translate(ast)
	if err != nil {
		fmt.Printf("Translation Error: %s\n", err.Error())
		return
	}
	fmt.Println(result)
}

// printUsage prints brief usage information
func printUsage() {
	fmt.Fprintln(os.Stderr, "Error: No expression provided")
	fmt.Fprintln(os.Stderr, "Usage: gh luaexpr <expression>")
	fmt.Fprintln(os.Stderr, "Use --help for more information")
}

// printHelp prints detailed help information
func printHelp() {
	help := `gh luaexpr - Translate Lua if/then/else expressions to GitHub Actions syntax

USAGE
  gh luaexpr <expression>
  gh luaexpr [flags]

DESCRIPTION
  Translates Lua-style if/then/elseif/else/end expressions into GitHub Actions
  expression syntax. All conditions are automatically wrapped in parentheses to
  ensure proper precedence.

EXAMPLES
  # Simple if/then/else
  gh luaexpr "needs.job.result == 'success' then 'deploy' else 'skip' end"
  Output: (needs.job.result == 'success') && 'deploy' || 'skip'

  # With elseif branches
  gh luaexpr "if github.ref == 'refs/heads/main' then 'prod' elseif github.ref == 'refs/heads/staging' then 'staging' else 'dev' end"
  Output: (github.ref == 'refs/heads/main') && 'prod' || (github.ref == 'refs/heads/staging') && 'staging' || 'dev'

  # With logical operators
  gh luaexpr "needs.job1.result == 'success' and needs.job2.result == 'success' then 'proceed' else 'skip' end"
  Output: (needs.job1.result == 'success' && needs.job2.result == 'success') && 'proceed' || 'skip'

  # Nested expressions
  gh luaexpr "if github.ref == 'refs/heads/main' then if needs.test.result == 'success' then 'prod' else 'staging' end else 'dev' end"
  Output: (github.ref == 'refs/heads/main') && ((needs.test.result == 'success') && 'prod' || 'staging') || 'dev'

OPERATOR TRANSLATION
  Lua          GitHub Actions
  ----         --------------
  and          &&
  or           ||
  not          !
  ==           ==
  != or ~=     !=
  <, >, <=, >= (same)

FLAGS
  -h, --help     Show this help message
  -v, --version  Show version information
  --debug        Show debug information (tokens and AST)

NOTES
  - The 'if' keyword at the start is optional
  - All conditions are automatically wrapped in parentheses
  - Nested if expressions in result values are supported
  - GitHub context variables (needs.*, github.*, etc.) are passed through as-is

VERSION
  gh-luaexpr version %s

For more information, visit: https://github.com/cli/gh-luaexpr
`
	fmt.Printf(help, version)
}