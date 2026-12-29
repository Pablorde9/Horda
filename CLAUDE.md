# Horda

Read `PLAN.md` first: it has the decisions, milestones and current status. Update its status line when a milestone ends.

## How to work here
- Pablo writes `internal/queue`, `internal/wal` and the publisher and consumer in `rabbit/`. Guide with questions, small steps and reviews; do not write those for him
  unless he asks. Scaffolding, CLI, Python and charts can be written directly.
- He is learning Go and backend: explain the why briefly. Chat in the language he uses.
- One milestone at a time. Do not start the agent before the M2 checkpoint passes.
- If a decision in the plan turns out wrong, say so and change the plan; do not work around it silently.

## Code rules
- `internal/queue`, `internal/wal` and `internal/sim`: no goroutines, no `time.Now`, no global random, no behavior that
  depends on map iteration order. Time and randomness are passed in.
- Core uses only the Go standard library. RabbitMQ and PostgreSQL clients live only in `rabbit/`, a separate Go module.
- The attacker must never see which bug switch is active.
- Report results as they are, including when random chaos wins.

## Git
- Do not add a Claude co-author line to commits. Use the email in the global git config.
- Commit or push only when asked.
- Use no code, data or internal names from any employer.
