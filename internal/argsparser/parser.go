package argsparser

import "strings"

func Parse(args []string, urls *[]string, flags map[string]string) {
	for _, v := range args {
		if string(v[0]) == "-" {
			rCmd := strings.ReplaceAll(v, "-", "")
			cmd, val, ok := strings.Cut(rCmd, "=")

			if !ok {
				cmd = rCmd
				val = ""
			}

			flags[cmd] = val
			continue
		}
		*urls = append(*urls, v)
	}
}
