package jobs

import (
	"context"
	"log/slog"

	"github.com/hibiken/asynq"
)

const (
	TypeReportGenerate = "report:generate"
	TypeImageProcess   = "prescription_image:process"
)

func RegisterHandlers(mux *asynq.ServeMux, logger *slog.Logger) {
	mux.HandleFunc(TypeReportGenerate, func(ctx context.Context, task *asynq.Task) error {
		logger.Info("report job received", "payload", string(task.Payload()))
		return nil
	})
	mux.HandleFunc(TypeImageProcess, func(ctx context.Context, task *asynq.Task) error {
		logger.Info("prescription image job received", "payload", string(task.Payload()))
		return nil
	})
}
