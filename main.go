package main

import "github.com/iamkorun/gitclean/cmd"

// version info set via ldflags at build time
var (
	version = "dev"
	commit  = "none"
)

func main() {
	cmd.SetVersionInfo(version, commit)
	cmd.Execute()
}
