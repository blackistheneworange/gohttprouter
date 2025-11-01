package gohttprouter

import (
	"fmt"
	"os"
)

var prefix string = "[gohttprouter]"

func logPrepare(items ...interface{}) []interface{} {
	itemsToPrint := make([]interface{}, 0, len(items)+1)
	itemsToPrint = append(itemsToPrint, prefix)
	for _, item := range items {
		itemsToPrint = append(itemsToPrint, item)
	}

	return itemsToPrint
}

func logPrint(items ...interface{}) {
	fmt.Println(logPrepare(items...)...)
}

func logFatal(items ...interface{}) {
	fmt.Println(logPrepare(items...)...)
	os.Exit(1)
}

func logFormat(separator rune, items ...interface{}) string {
	formatters := ""
	finalItems := make([]interface{}, 0, len(items)*2-1)

	for idx := range items {
		formatters += "%v"
		finalItems = append(finalItems, items[idx])
		if idx < len(items)-1 {
			formatters += "%c"
			finalItems = append(finalItems, separator)
		}
	}
	return fmt.Sprintf(formatters, finalItems...)
}
