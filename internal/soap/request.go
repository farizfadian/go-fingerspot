package soap

import "fmt"

// BuildRequest constructs a SOAP XML request body for the given command.
func BuildRequest(command, key string, args map[string]string) string {
	xml := fmt.Sprintf("<%s>\n", command)
	xml += fmt.Sprintf("<ArgComKey xsi:type=\"xsd:integer\">%s</ArgComKey>\n", key)

	if len(args) > 0 {
		xml += "<Arg>\n"
		for k, v := range args {
			argType := inferType(v)
			xml += fmt.Sprintf("<%s xsi:type=\"xsd:%s\">%s</%s>\n", k, argType, v, k)
		}
		xml += "</Arg>\n"
	}

	xml += fmt.Sprintf("</%s>", command)
	return xml
}

// BuildRequestOrdered constructs a SOAP XML request with arguments in a specific order.
func BuildRequestOrdered(command, key string, args []Arg) string {
	xml := fmt.Sprintf("<%s>\n", command)
	xml += fmt.Sprintf("<ArgComKey xsi:type=\"xsd:integer\">%s</ArgComKey>\n", key)

	if len(args) > 0 {
		xml += "<Arg>\n"
		for _, a := range args {
			argType := inferType(a.Value)
			if a.Type != "" {
				argType = a.Type
			}
			xml += fmt.Sprintf("<%s xsi:type=\"xsd:%s\">%s</%s>\n", a.Name, argType, a.Value, a.Name)
		}
		xml += "</Arg>\n"
	}

	xml += fmt.Sprintf("</%s>", command)
	return xml
}

// Arg represents a named argument with optional type override.
type Arg struct {
	Name  string
	Value string
	Type  string // optional: "integer", "string". Auto-detected if empty.
}

func inferType(value string) string {
	// Check if all characters are digits
	if len(value) > 0 {
		allDigits := true
		for _, c := range value {
			if c < '0' || c > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			return "integer"
		}
	}
	return "string"
}
