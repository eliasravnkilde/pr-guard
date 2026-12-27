package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMalformedCommandDiagnostics(t *testing.T) {
	const marker = "synthetic-private-marker"
	for _, tc := range []struct {
		args    []string
		message string
		stdout  string
	}{
		{[]string{"doctor", "--backend=" + marker}, "write --backend and the path as two arguments", invalidCommandOutput},
		{[]string{"tools", "--config=" + marker}, "write --config and the path as two arguments", invalidCommandOutput},
		{[]string{"read", "--backend=" + marker, "status"}, "write --backend and the path as two arguments", invalidCommandOutput},
		{[]string{"read", "--config=" + marker}, "write --config and the path as two arguments", unknownOperationOutput},
		{[]string{"read"}, "read needs an operation name", invalidCommandOutput},
		{[]string{"read", "--version"}, "read --version needs a version and an operation name", invalidCommandOutput},
		{[]string{"read", "--version", "1"}, "read --version needs a version and an operation name", invalidCommandOutput},
		{[]string{"read", "status", marker}, "unexpected argument", invalidCommandOutput},
		{[]string{"version", marker}, "unexpected argument", invalidCommandOutput},
		{[]string{"mcp", marker}, "unexpected argument", ""},
		{[]string{"read", marker}, "unknown operation", unknownOperationOutput},
		{[]string{marker}, "unknown command", invalidCommandOutput},
	} {
		var out, diag bytes.Buffer
		code := runCLI(t.Context(), tc.args, strings.NewReader("{}"), &out, &diag, nil)
		if code != 2 || out.String() != tc.stdout || diag.String() != "pr-guard: "+tc.message+helpHint+"\n" ||
			strings.Contains(out.String()+diag.String(), marker) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", tc.args, code, out.String(), diag.String())
		}
	}
}

const (
	invalidCommandOutput   = "{\"outcome\":\"invalid_request\"}\n"
	unknownOperationOutput = "{\"version\":1,\"outcome\":\"invalid_request\",\"reason\":\"unknown_operation\"}\n"
)
