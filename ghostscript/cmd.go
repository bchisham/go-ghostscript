package ghostscript

import (
	"io"
	"os/exec"
)

type command struct {
	*exec.Cmd
}

func createCmd(name string, stdout io.Writer, stderr io.Writer, stdin io.Reader, args ...string) *command {
	cmd := exec.Command(name, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = stdin
	return &command{cmd}
}

func (cmd command) applyOptions(options ...Option) {
	cfg := &config{}
	for _, option := range options {
		option(cfg)
	}
	if cfg.gsPath != "" {
		cmd.Path = cfg.gsPath
	}
	if cfg.device != "" {
		cmd.Args = append(cmd.Args, "-sDEVICE="+string(cfg.device))
	}
	if cfg.outputFile != "" {
		cmd.Args = append(cmd.Args, "-sOutputFile="+cfg.outputFile)
	}
	if cfg.paperSize != "" {
		cmd.Args = append(cmd.Args, "-sPAPERSIZE="+string(cfg.paperSize))
	}
	if cfg.pdfSettings != "" {
		cmd.Args = append(cmd.Args, "-dPDFSETTINGS="+cfg.pdfSettings)
	}
	if cfg.compatibilityLevel != "" {
		cmd.Args = append(cmd.Args, "-dCompatibilityLevel="+cfg.compatibilityLevel)
	}
	if cfg.nopause {
		cmd.Args = append(cmd.Args, "-dNOPAUSE")
	}
	if cfg.batch {
		cmd.Args = append(cmd.Args, "-dBATCH")
	}
	if cfg.quiet {
		cmd.Args = append(cmd.Args, "-dQUIET")
	}
	if cfg.outputFile != "" {
		cmd.Args = append(cmd.Args, "-sOutputFile="+cfg.outputFile)
	}
	if cfg.inputFile != "" {
		cmd.Args = append(cmd.Args, cfg.inputFile)
	}

}

func (c *command) runWrapError() error {
	return c.Run()
}
