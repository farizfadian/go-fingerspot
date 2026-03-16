package soap

import (
	"strings"
)

// Row represents a single data row from the device response.
type Row map[string]string

// Response represents a parsed SOAP response.
type Response struct {
	Command     string
	Rows        []Row
	Information string
	RawBody     string
}

// ParseResponse parses the XML response body from the device.
// The device returns non-standard XML (no SOAP envelope), so we parse manually.
func ParseResponse(body string) *Response {
	resp := &Response{RawBody: body}

	// Extract command name from response tag (e.g., <GetAttLogResponse>)
	if start := strings.Index(body, "<"); start != -1 {
		end := strings.Index(body[start+1:], ">")
		if end != -1 {
			tag := body[start+1 : start+1+end]
			// Remove "Response" suffix to get command name
			if strings.HasSuffix(tag, "Response") {
				resp.Command = strings.TrimSuffix(tag, "Response")
			}
		}
	}

	// Extract <Information> if present
	resp.Information = extractTag(body, "Information")

	// Extract all <Row> elements
	remaining := body
	for {
		rowStart := strings.Index(remaining, "<Row>")
		if rowStart == -1 {
			break
		}
		rowEnd := strings.Index(remaining[rowStart:], "</Row>")
		if rowEnd == -1 {
			break
		}

		rowContent := remaining[rowStart+5 : rowStart+rowEnd]
		row := parseRow(rowContent)
		if len(row) > 0 {
			resp.Rows = append(resp.Rows, row)
		}

		remaining = remaining[rowStart+rowEnd+6:]
	}

	return resp
}

// parseRow extracts key-value pairs from a Row XML fragment.
func parseRow(content string) Row {
	row := make(Row)
	remaining := content

	for {
		// Find opening tag
		tagStart := strings.Index(remaining, "<")
		if tagStart == -1 {
			break
		}
		tagEnd := strings.Index(remaining[tagStart+1:], ">")
		if tagEnd == -1 {
			break
		}

		tagName := remaining[tagStart+1 : tagStart+1+tagEnd]

		// Skip self-closing tags
		if strings.HasSuffix(tagName, "/") {
			remaining = remaining[tagStart+1+tagEnd+1:]
			continue
		}

		// Find closing tag
		closeTag := "</" + tagName + ">"
		closeStart := strings.Index(remaining[tagStart+1+tagEnd+1:], closeTag)
		if closeStart == -1 {
			remaining = remaining[tagStart+1+tagEnd+1:]
			continue
		}

		value := remaining[tagStart+1+tagEnd+1 : tagStart+1+tagEnd+1+closeStart]
		row[tagName] = strings.TrimSpace(value)

		remaining = remaining[tagStart+1+tagEnd+1+closeStart+len(closeTag):]
	}

	return row
}

// extractTag extracts the content of a specific XML tag from the body.
func extractTag(body, tag string) string {
	openTag := "<" + tag + ">"
	closeTag := "</" + tag + ">"

	start := strings.Index(body, openTag)
	if start == -1 {
		return ""
	}

	contentStart := start + len(openTag)
	end := strings.Index(body[contentStart:], closeTag)
	if end == -1 {
		return ""
	}

	return strings.TrimSpace(body[contentStart : contentStart+end])
}
