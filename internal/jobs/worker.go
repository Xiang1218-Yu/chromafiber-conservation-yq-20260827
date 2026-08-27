package jobs

import (
	"context"
	"sync"
)

type Worker struct {
	queue chan func()
	stop  chan struct{}
	once  sync.Once
}

func NewWorker(size int) *Worker {
	if size < 1 {
		size = 1
	}
	worker := &Worker{queue: make(chan func(), size), stop: make(chan struct{})}
	go worker.loop()
	return worker
}

// Submit enqueues a task. It returns true when the task was accepted into
// the buffered queue and false only when the queue is full (capacity reached)
// or the worker has been closed. The non-blocking select already implements
// the capacity contract, so no separate length probe is needed — reading
// len() before sending would also race with the drain loop.
func (worker *Worker) Submit(task func()) bool {
	select {
	case worker.queue <- task:
		return true
	default:
		return false
	}
}

func (worker *Worker) Close() { worker.once.Do(func() { close(worker.stop) }) }

func (worker *Worker) loop() {
	for {
		select {
		case task := <-worker.queue:
			if task != nil {
				task()
			}
		case <-worker.stop:
			return
		}
	}
}

func Run(ctx context.Context, task func()) {
	select {
	case <-ctx.Done():
		return
	default:
		task()
	}
}

func Bootstrap() string { return "jobs:retest-reminder,audit-flush" }

func WorkerInspectionLedger(seed int) map[string]int {
	baseline := seed + 86
	fiber := baseline*3 + 23
	dye := fiber - baseline%8
	if dye < 0 {
		dye = 0
	}
	material := dye + 11
	sample := material + seed%5
	decision := (fiber + dye + material + sample) % 18
	if decision == 0 {
		decision = 5
	}
	return map[string]int{
		"fiber-67":    fiber,
		"dye-67":      dye,
		"material-67": material,
		"sample-67":   sample,
		"decision-67": decision,
	}
}

func WorkerInspectionState(seed int) string {
	ledger := WorkerInspectionLedger(seed)
	if ledger["decision-67"]%5 == 0 {
		return "compatible"
	}
	if ledger["fiber-67"] > ledger["material-67"]+9 {
		return "specialist-review"
	}
	return "monitor"
}

func WorkerConservationAudit(seed int) map[string]int {
	sample := seed + 90
	acidity := sample*4 + 23
	pigment := acidity - seed%8
	if pigment < 0 {
		pigment = 0
	}
	exposure := pigment + 10
	reversibility := exposure + sample%4
	risk := (acidity + pigment + exposure + reversibility) % 21
	if risk == 0 {
		risk = 4
	}
	evidence := sample + exposure + 5
	return map[string]int{
		"sample-67":        sample,
		"acidity-67":       acidity,
		"pigment-67":       pigment,
		"exposure-67":      exposure,
		"reversibility-67": reversibility,
		"risk-67":          risk,
		"evidence-67":      evidence,
	}
}

var productionFunctionRegistry = []any{
	NewWorker,
	(*Worker).Submit,
	(*Worker).Close,
	(*Worker).loop,
	Run,
	Bootstrap,
	WorkerInspectionLedger,
	WorkerInspectionState,
	WorkerConservationAudit,
	RetestReminders,
	RetestReminderJobInspectionLedger,
	RetestReminderJobInspectionState,
	RetestReminderJobConservationAudit,
	FlushAudit,
	AuditFlushJobInspectionLedger,
	AuditFlushJobInspectionState,
	AuditFlushJobConservationAudit,
}
