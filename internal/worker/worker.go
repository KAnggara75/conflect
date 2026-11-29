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
 * @author KAnggara75 on Mon 22/09/25 07.41
 * @project conflect worker
 * https://github.com/KAnggara75/conflect/tree/main/internal/worker
 */

package worker

import (
	"log/slog"

	"github.com/KAnggara75/conflect/internal/service"
)

func Start(q *service.Queue, s *service.ConfigService) {
	for branch := range q.Dequeue() {
		if err := s.UpdateRepo(branch); err != nil {
			slog.Error("repo update failed", "branch", branch, "error", err)
		} else {
			slog.Info("repo updated successfully", "branch", branch)
		}
	}
}
