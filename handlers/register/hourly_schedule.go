package register

import (
	"context"
	"log/slog"

	"github.com/jarrod-lowe/jmail-note/rdk-managed/schedule"
)

// Hourly tells core what a note is. The same again changes nothing, so a run can come twice. If core doesn't take it, the
// last good one stays in use there, and the run fails: AWS tries twice more, and then the function's alarm goes off.
func (h *Handler) Hourly(ctx context.Context, _ schedule.Run) error {
	if err := h.core.Register(ctx, h.manifest); err != nil {
		return err // typekit's errors are safe to log
	}
	slog.InfoContext(ctx, "core knows what a note is")
	return nil
}
