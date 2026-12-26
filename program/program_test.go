package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-hexdump/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), clitest.Files{
		"two": "x y\n",
	}, []clitest.Case{
		{
			Args: []string{"two"}, Stdin: stdin, Stdout: "0000000 2078 0a79                              \n0000004\n",
		},
		{
			Args: []string{
				"-C",
				"two",
			}, Stdin: stdin, Stdout: "00000000  78 20 79 0a                                       |x y.|\n00000004\n",
		},
	})
}
