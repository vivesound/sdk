// Copyright (c) ViveSound, LLC.
// All rights reserved.

package console

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"slices"
	"text/tabwriter"

	"github.com/fatih/color"
)

func PrintTable(header []string, rows [][]string, prefix string) error {
	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	for _, row := range slices.Concat([][]string{header}, rows) {
		if len(row) == 0 {
			continue
		}
		for i, cell := range row {
			if i > 0 {
				_, _ = fmt.Fprint(w, "\t")
			}
			_, _ = fmt.Fprint(w, cell)
		}
		_, _ = fmt.Fprint(w, "\n")
	}

	_ = w.Flush()

	if len(header) != 0 && !color.NoColor {
		hline, _ := buf.ReadString('\n')
		_, err := color.New(color.FgHiBlue).Fprint(Output, prefix+hline)
		if err != nil {
			return err
		}
	}

	var out bytes.Buffer
	scanner := bufio.NewScanner(&buf)
	for scanner.Scan() {
		_, _ = fmt.Fprintln(&out, prefix+scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	_, err := io.Copy(Output, &out)
	return err
}
