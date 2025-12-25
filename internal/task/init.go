package task

import (
	"trade-service/internal/task/logic"

	"github.com/robfig/cron/v3"
)

func Run() {
	c := cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)), cron.WithSeconds())
	_, _ = c.AddFunc("@every 3s", logic.SyncCurrencyRates)

	c.Start()
}
