/*
 * Copyright (c) 2025 KAnggara75
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * See <https://www.gnu.org/licenses/gpl-3.0.html>.
 *
 * @author KAnggara75
 * @project conflect logger
 */

package logger

import (
	"log/slog"
	"testing"
)

func TestInit(t *testing.T) {
	tests := []struct {
		name   string
		format string
		level  string
	}{
		{"default json info", "", ""},
		{"text debug", "text", "debug"},
		{"json warn", "json", "warn"},
		{"json warning", "json", "warning"},
		{"json error", "json", "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := Init(tt.format, tt.level)
			if l == nil {
				t.Fatal("expected non-nil logger")
			}
			if slog.Default() != l {
				t.Fatal("expected slog.Default to match initialized logger")
			}
		})
	}
}
