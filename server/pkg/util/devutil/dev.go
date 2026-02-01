package devutil

import "encoding/json"

func Indent(s any) string {
	b, _ := json.MarshalIndent(s, "", "\t")
	return string(b)
}
