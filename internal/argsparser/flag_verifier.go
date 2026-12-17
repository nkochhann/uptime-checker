package argsparser

import (
	"fmt"
	"strconv"
)

func VerifyFlags(flags map[string]string, times *int, parallel *bool) {
	if v, ok := flags["times"]; ok {
		if v != "" {
			i, err := strconv.Atoi(v)
			if err != nil {
				fmt.Println(err)
			}

			*times = i
		}
	}

	if v, ok := flags["parallel"]; ok {
		if v != "false" {
			*parallel = true
		}
	}
}
