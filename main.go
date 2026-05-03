package main

import "os"

func main() {
	if len(os.Args) > 1 {
		if runCommandLine(os.Args[1]) {
			return
		}
	}

	if err := runGUI(); err != nil {
		showMessage(0, t("起動エラー", "Startup Error"), err.Error(), mbOK|mbIconError)
		os.Exit(1)
	}
}
