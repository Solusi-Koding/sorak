package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule registers recurring background tasks for the application.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	// go.laravel.com/schedule evaluates time expressions in UTC.
	// 17:00 UTC equals 00:00 WIB (Asia/Jakarta).
	s.Command("demo:reset").DailyAt("17:00").WithoutOverlapping().When(DemoEnabled)
}
