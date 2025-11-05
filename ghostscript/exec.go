package ghostscript

import "io"

func Exec(out io.Writer, errStream io.Writer, inputFileName string, options ...Option) error {
	cmd := createCmd("gs", out, errStream, nil)
	options = append([]Option{WithInputFile(inputFileName)}, options...)
	cmd.applyOptions(options...)
	return cmd.runWrapError()

}
