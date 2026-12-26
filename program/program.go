// Package program describes the program yup-hexdump, which shows the bytes of files.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-hexdump"
)

const synopsis = `hexdump [OPTION]... [FILE]...

Display the contents of all FILEs as hexadecimal numbers.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "hexdump",
		Summary:  "display file contents in hexadecimal",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Hexdump),
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("canonical", "C", "canonical hex+ASCII display", command.HexdumpCanonical),
		},
	}
}
