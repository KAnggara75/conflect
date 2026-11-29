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
 * @project conflect worker
 * https://github.com/KAnggara75/conflect/tree/main/internal/worker
 */

package worker

import (
	"log/slog"
	"time"

	"github.com/KAnggara75/conflect/internal/config"
	"github.com/KAnggara75/conflect/internal/service"
)

// StartPeriodicPull starts a ticker if cfg.PullInterval > 0 and periodically enqueues all branches.
func StartPeriodicPull(cfg *config.Config, q *service.Queue, s *service.ConfigService) {
	if cfg == nil || cfg.PullInterval <= 0 {
		slog.Info("periodic pull disabled (PULL_INTERVAL is not set or <= 0)")
		return
	}

	slog.Info("starting periodic pull worker", "interval_seconds", cfg.PullInterval)

	ticker := time.NewTicker(time.Duration(cfg.PullInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		branches, err := s.ListBranches()
		if err != nil {
			slog.Error("failed to list branches for periodic pull", "error", err)
			continue
		}

		slog.Info("periodic pull triggered", "branch_count", len(branches))
		for _, branch := range branches {
			if q.Enqueue(branch) {
				slog.Info("enqueued branch via periodic pull", "branch", branch)
			} else {
				slog.Warn("queue full, skipped periodic pull", "branch", branch)
			}
		}
	}
}
