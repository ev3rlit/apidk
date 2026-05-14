package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/ev3rlit/apidk"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return fmt.Errorf("command is required")
	}

	switch args[0] {
	case "inspect":
		return runInspect(args[1:], stdout)
	case "call":
		return runCall(args[1:], stdout)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runInspect(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("inspect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	specPath := flags.String("spec", "", "OpenAPI spec path")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *specPath == "" {
		return fmt.Errorf("--spec is required")
	}

	runtime, err := apidk.Load(*specPath)
	if err != nil {
		return err
	}

	writer := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	for _, op := range runtime.Operations() {
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", op.OperationID, op.Method, op.Path, op.Summary)
	}
	return writer.Flush()
}

func runCall(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("call", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	specPath := flags.String("spec", "", "OpenAPI spec path")
	operationID := flags.String("operation", "", "operationId to call")
	params := paramValues{}
	flags.Var(&params, "param", "parameter as key=value")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *specPath == "" {
		return fmt.Errorf("--spec is required")
	}
	if *operationID == "" {
		return fmt.Errorf("--operation is required")
	}

	runtime, err := apidk.Load(*specPath)
	if err != nil {
		return err
	}

	res, err := runtime.Call(context.Background(), *operationID, params.Map())
	if err != nil {
		return err
	}

	_, err = stdout.Write(res.Body)
	return err
}

func printUsage(writer io.Writer) {
	fmt.Fprintln(writer, "usage:")
	fmt.Fprintln(writer, "  apidk inspect --spec <openapi.yaml>")
	fmt.Fprintln(writer, "  apidk call --spec <openapi.yaml> --operation <operationId> --param key=value")
}

type paramValues []string

func (values *paramValues) String() string {
	return strings.Join(*values, ",")
}

func (values *paramValues) Set(value string) error {
	if !strings.Contains(value, "=") {
		return fmt.Errorf("param must be key=value: %q", value)
	}
	*values = append(*values, value)
	return nil
}

func (values paramValues) Map() map[string]string {
	params := make(map[string]string, len(values))
	for _, value := range values {
		key, val, _ := strings.Cut(value, "=")
		params[key] = val
	}
	return params
}
