package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, c := range []struct {
		args string
		code int
		want []string
	}{
		{"94:2h", 0, []string{"200%", "43.5%", "87.1%", "85 dBA"}},
		{"-nrr 25 94:2h 88.5:3h30m", 0, []string{"NRR 25", "from "}},
		{"118:1s", 0, []string{"over 115 dBA", "Railroads only"}},
		{"140:1s", 0, []string{"over 115 dBA"}},
		{"-rules", 0, []string{"85 A-weighted decibels", "ecfr.gov", "read 2026-"}},
		{"-version", 0, []string{"0.1.0"}},
		{"94", 2, []string{"write a level and a time"}},
		{"loud:2h", 2, []string{"not a number"}},
		{"94:two", 2, []string{"not a duration"}},
		{"94:30h", 2, []string{"at most 24"}},
		{"-days 8 94:2h", 2, []string{"from 1 to 7"}},
		{"-nrr 25 60:2h", 2, []string{"gives none"}},
		{"-nrr 25 118:1m", 2, []string{"gives none"}},
		{"", 2, []string{"Usage"}},
	} {
		var out, errw bytes.Buffer
		if code := run(strings.Fields(c.args), &out, &errw); code != c.code {
			t.Errorf("%q: exit %d, want %d (%s)", c.args, code, c.code, errw.String())
		}
		for _, w := range c.want {
			if !strings.Contains(out.String()+errw.String(), w) {
				t.Errorf("%q: %q missing from\n%s%s", c.args, w, out.String(), errw.String())
			}
		}
		if c.args == "140:1s" && strings.Contains(out.String(), "Railroads") {
			t.Error("railroad exception printed above 120 dBA")
		}
	}
	var out bytes.Buffer
	var got map[string]any
	if run([]string{"-json", "-days", "3", "94:2h"}, &out, &out) != 0 || json.Unmarshal(out.Bytes(), &got) != nil || len(got["rules"].([]any)) != 7 {
		t.Errorf("json: %s", out.String())
	}
}
