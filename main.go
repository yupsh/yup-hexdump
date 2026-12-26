// Command yup-hexdump shows the bytes of files.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-hexdump"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `hexdump [OPTION]... [FILE]...

Display the contents of all FILEs as hexadecimal numbers.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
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

func main() { cli.Main(program(), version, cli.ThisProcess()) }
