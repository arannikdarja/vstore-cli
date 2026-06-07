package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/arannikdarja/vstore-cli/internal/store"
)

const usage = `usage: vstore [--store path] <command> [args]

commands:
  put <id> <vector.json>    store or replace a vector
  query <vector.json>       rank stored vectors by cosine similarity
  list                      print stored ids
  delete <id>               remove a vector

Each command accepts --store PATH (default: vstore.json).`

func Run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, usage)
		return 2
	}
	switch args[0] {
	case "put":
		return runPut(args[1:], out, errOut)
	case "query":
		return runQuery(args[1:], out, errOut)
	case "list":
		return runList(args[1:], out, errOut)
	case "delete":
		return runDelete(args[1:], out, errOut)
	case "help", "-h", "--help":
		fmt.Fprintln(out, usage)
		return 0
	default:
		fmt.Fprintf(errOut, "unknown command %q\n", args[0])
		return 2
	}
}

func newFlags(name string, errOut io.Writer) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(errOut)
	path := fs.String("store", "vstore.json", "path to store file")
	return fs, path
}

func runPut(args []string, out, errOut io.Writer) int {
	fs, path := newFlags("put", errOut)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) != 2 {
		fmt.Fprintln(errOut, "usage: vstore put [--store path] <id> <vector.json>")
		return 2
	}
	values, err := readVector(rest[1])
	if err != nil {
		fmt.Fprintf(errOut, "read vector: %v\n", err)
		return 1
	}
	ix, err := store.Load(*path)
	if err != nil {
		fmt.Fprintf(errOut, "load store: %v\n", err)
		return 1
	}
	if err := ix.Put(rest[0], values); err != nil {
		fmt.Fprintf(errOut, "put vector: %v\n", err)
		return 1
	}
	if err := ix.Save(*path); err != nil {
		fmt.Fprintf(errOut, "save store: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "stored %s (%d dims)\n", rest[0], len(values))
	return 0
}

func runQuery(args []string, out, errOut io.Writer) int {
	fs, path := newFlags("query", errOut)
	k := fs.Int("k", 5, "number of matches")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(errOut, "usage: vstore query [--store path] [--k n] <vector.json>")
		return 2
	}
	values, err := readVector(rest[0])
	if err != nil {
		fmt.Fprintf(errOut, "read vector: %v\n", err)
		return 1
	}
	ix, err := store.Load(*path)
	if err != nil {
		fmt.Fprintf(errOut, "load store: %v\n", err)
		return 1
	}
	matches, err := ix.Query(values, *k)
	if err != nil {
		fmt.Fprintf(errOut, "query: %v\n", err)
		return 1
	}
	for _, m := range matches {
		fmt.Fprintf(out, "%s\t%.6f\n", m.ID, m.Score)
	}
	return 0
}

func runList(args []string, out, errOut io.Writer) int {
	fs, path := newFlags("list", errOut)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(errOut, "usage: vstore list [--store path]")
		return 2
	}
	ix, err := store.Load(*path)
	if err != nil {
		fmt.Fprintf(errOut, "load store: %v\n", err)
		return 1
	}
	for _, id := range ix.IDs() {
		fmt.Fprintln(out, id)
	}
	return 0
}

func runDelete(args []string, out, errOut io.Writer) int {
	fs, path := newFlags("delete", errOut)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(errOut, "usage: vstore delete [--store path] <id>")
		return 2
	}
	ix, err := store.Load(*path)
	if err != nil {
		fmt.Fprintf(errOut, "load store: %v\n", err)
		return 1
	}
	if !ix.Delete(rest[0]) {
		fmt.Fprintf(out, "not found: %s\n", rest[0])
		return 1
	}
	if err := ix.Save(*path); err != nil {
		fmt.Fprintf(errOut, "save store: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "deleted %s\n", rest[0])
	return 0
}

func readVector(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var values []float64
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("expected a JSON array of numbers: %w", err)
	}
	return values, nil
}
