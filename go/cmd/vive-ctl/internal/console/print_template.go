// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/fatih/color"
)

var templateFuncs = template.FuncMap{
	"title": func(s string) string {
		return color.New(color.FgHiWhite, color.Bold).Sprint(s)
	},
	"key": func(s string) string {
		return color.New(color.FgBlue, color.Bold).Sprint(s)
	},
	"value": func(s string) string {
		return color.New(color.FgGreen).Sprint(s)
	},
	"accented": func(s string) string {
		return color.New(color.FgYellow).Sprint(s)
	},
	"dimmed": func(s string) string {
		return color.New(color.FgHiBlack).Sprint(s)
	},
	"lower": func(s string) string {
		return strings.ToLower(s)
	},
	"upper": func(s string) string {
		return strings.ToUpper(s)
	},
	"quote": func(s string) string {
		return strconv.Quote(s)
	},
	"float": func(f float64) string {
		return strconv.FormatFloat(f, 'f', -1, 64)
	},
	"floatlist": func(fl []float64) string {
		if len(fl) == 0 {
			return "[]"
		}
		parts := make([]string, len(fl))
		for i, f := range fl {
			parts[i] = strconv.FormatFloat(f, 'f', -1, 64)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	},
	"datetime": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Local().Format(time.RFC1123Z)
	},
	"timestamp": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Local().Format("2006-01-02 15:04:05.000")
	},
	"timecode": func(d time.Duration) string {
		d = d.Truncate(time.Second)
		hh := int(d.Hours())
		mm := int(d.Minutes()) % 60
		ss := int(d.Seconds()) % 60
		return fmt.Sprintf("%02d:%02d:%02d", hh, mm, ss)
	},
}

func buildTemplate(tmplText string) *template.Template {
	tmpl, err := template.New("output").Funcs(templateFuncs).Parse(tmplText)
	if err != nil {
		panic(err)
	}
	return tmpl
}

func PrintTemplate(tmplText string, data any) error {
	var b bytes.Buffer
	if err := buildTemplate(tmplText).Execute(&b, data); err != nil {
		panic(err)
	}
	_, err := io.Copy(Output, &b)
	return err
}
