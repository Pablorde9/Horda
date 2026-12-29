# Horda: an AI that learns to break backends

Status: M0 scaffolding written on 2026-12-29 and passing locally. **Next step: push to GitHub and see CI pass, which ends M0.**

## In one paragraph

A job queue in Go runs inside a deterministic simulator that controls time, network, disk and crashes. An attacker decides
which fault to cause and when, and wins if the queue breaks one of its promises. Every bug found becomes a replay that
anyone can run again. The question: **does a trained agent find bugs with fewer attempts than random chaos?**

It continues Pablo's PvZ project: there an agent learned to survive the horde; here the agent is the horde.

## Grill me: questions and decisions

**1. Who is it for, and what should it prove?**
Recruiters and other developers. It should show backend skill first (state, failures, durability, testing) and ML second.
The queue and simulator must be worth showing even if the agent fails.

**2. What exactly does the queue promise?**
"Runs exactly once" is impossible to guarantee when workers can crash, so we do not claim it. A job may *run* more than once.
The promises (invariants) are:
- **I1 Durable:** a job confirmed to the client is never lost, even after a crash.
- **I2 One result:** each job has at most one accepted completion.
- **I3 No stale worker:** a worker whose lease expired and was given to another cannot complete the job (fencing token).
- **I4 No duplicate job:** enqueueing again with the same idempotency key does not create a second job.
- **I5 Progress:** after faults stop, every job ends as completed or dead-letter within a fixed simulated time.

**3. How big is the system?**
One server, several workers and clients. Operations: enqueue, lease, heartbeat, complete, fail. Retries with a limit, then
dead-letter. No replication or consensus in version 1: that is a different project.

**4. Where is the data stored?**
In our own append-only log (WAL), behind a small disk interface. PostgreSQL would hide the crashes and break determinism.
The simulated disk can lose writes that were not synced and leave the last record incomplete.

**5. How do we get determinism in Go?**
The core is a single-threaded state machine: it receives an event and the current time, and returns what to send and write.
Inside the core and simulator: no goroutines, no `time.Now`, no global random, no decisions that depend on map order. One
seeded generator per run. Real mode puts HTTP, real time and a real disk around the same core.
Test: the same seed and actions must give the same trace hash, 1,000 times.

**6. What can the attacker do?**
At each decision: do nothing; drop, duplicate or delay a pending message; crash and restart the server; pause a worker.
Each run has a limited fault budget, otherwise "break everything" always wins. At the end faults stop, and I5 is checked.

**7. What are the bugs?**
About 8 realistic bugs, each behind a switch, at most one active per run:
1. confirms the enqueue before syncing the log
2. does not check the fencing token on complete
3. heartbeat revives an expired lease
4. ignores the idempotency key after a restart
5. recovery discards one valid record along with an incomplete one
6. duplicated complete message is accepted twice
7. retry counter resets on restart, so the job never reaches dead-letter
8. job whose lease expires during recovery is never offered again

The correct version must survive all attackers. A violation there is a real bug: keep it, it is the best story of the project.

**8. How do we avoid fooling ourselves?**
- Split the bugs: 5 for development and 3 held out. Choose the split before training and do not look at held-out results early.
- The agent never sees which bug is active.
- Write hypotheses and the comparison rule in `docs/hypotheses.md` before the final run.
- Count the agent's training cost too, and report results with and without it.

**9. What do we compare against?**
- Uniform random.
- Tuned random: fault rates chosen on the development bugs. This is the one to beat.
- Novelty-guided search: prefers runs that reach unseen states, without a neural network.
- The trained agent.

**10. What do we measure?**
Simulated events until the first violation, median over at least 30 seeds per bug, with bootstrap intervals. Runs that find
nothing within the budget are counted as "not found", never dropped.

**11. What agent do we use?**
The simplest first: a bandit or tabular agent. Only then PPO in PyTorch. Reward: violation found, plus a small bonus for new
states. It observes a summary of the system: jobs per state, active leases and time left, pending messages, unsynced writes,
remaining fault budget.

**12. How do Go and Python talk?**
The Go simulator is a process that reads actions and writes observations as JSON lines, many games per process. Measure
the speed before changing to anything more complex.

**13. What happens when a bug is found?**
The run is saved as a file with seed and actions. `horda replay file` shows a readable timeline. `horda shrink file` removes
unnecessary faults until only the essential sequence is left.

**14. Who writes the code?**
Pablo writes the queue core and the WAL, with Claude asking questions and reviewing, because he must be able to explain them
in an interview. Claude can write the scaffolding, CLI, Python glue and charts. The README says how AI was used.

**15. Dashboard?**
No. A CLI and one good timeline image. A visual replay page is optional, after M7.

**16. What if random wins?**
We publish that. The result is about the question, not about the agent winning.

**17. What languages and tools?**
Go 1.27 with only the standard library for the core; RabbitMQ (`amqp091-go`) and PostgreSQL only in `rabbit/`; Python with PyTorch for the agent. Code and identifiers in English,
README in Portuguese and English. License: MIT.

**18. Where does RabbitMQ fit?**
Added on 2026-12-29 so Pablo can practice it. It stays **outside** the simulator: we cannot control its clock, network or disk,
so runs would not be deterministic. In `rabbit/` we build the same job flow on a real broker and check the same promises:

| Our queue | RabbitMQ | What to learn |
|---|---|---|
| enqueue confirmed after sync | durable queue, persistent messages, publisher confirms | when a message is really safe |
| lease and heartbeat | manual ack, prefetch, redelivery when the connection drops | why a job can run twice |
| fencing token, one result | nothing equivalent: we need an idempotent consumer, with a unique key in PostgreSQL | effect once on top of at-least-once delivery |
| idempotency key on enqueue | nothing by default: deduplicate in the consumer | why a retried publish creates duplicates |
| retry limit, dead-letter | quorum queue delivery limit, dead-letter exchange | what to do with poison messages |

Scenarios, each in a wrong and a right version: consumer dies before the ack; consumer dies after saving but before the ack;
broker restarts with and without persistence and confirms; publisher retries after losing the confirm; poison message.
These are scripted and repeated many times, and we report how often each one fails. They are **not** mixed into the
benchmark of attackers, which only uses the simulator. Check the current RabbitMQ docs when starting: defaults change.

## Milestones

| | Deliver | Done when |
|---|---|---|
| **M0** | Go module, folders, CI, first test | `go test ./...` passes locally and in CI |
| **M1** | Queue core in memory: enqueue, lease, heartbeat, complete, fail | I2, I3 and I4 have tests, including expired leases |
| **M2** | WAL, simulated disk and network, invariant checker, uniform random attacker | determinism test passes; random finds bug 1; the correct version survives 10,000 runs |
| **M3** | Replay and shrink | a bug found is reproduced from its file and reduced to a few faults |
| **M4** | The 8 bugs, tuned random and novelty search | benchmark table on the development bugs |
| **M5** | The same job flow on RabbitMQ, with real faults | every scenario in question 18 runs with one command, and the comparison table is written |
| **M6** | Python bridge, simple agent, then PPO | hypotheses written first; held-out bugs evaluated once |
| **M7** | Real mode over HTTP, README, charts, publish | a stranger can run a replay with one command |

**Checkpoint after M2:** if random chaos cannot find even an easy bug, or finds all of them instantly, fix the simulator or the
bugs before any ML. M0 to M4 already make a complete project.
M5 does not depend on the agent, nor the agent on M5, so they can swap.

## Folder structure

```
horda/
├── cmd/horda/        CLI: run, replay, shrink, bench, serve
├── internal/queue/   core state machine and bug switches
├── internal/wal/     append-only log and recovery
├── internal/sim/     clock, network, disk, faults, trace
├── internal/check/   invariants I1 to I5
├── internal/attack/  random, tuned and novelty attackers
├── rabbit/           job flow on RabbitMQ and its fault scenarios (separate Go module)
├── agent/            Python: bridge, simple agent, PPO
├── replays/          bugs found, one file each
└── docs/             hypotheses and results
```

## Not in version 1

Replication, consensus, cron jobs, priorities, a dashboard, RabbitMQ clusters, pointing the trained agent at RabbitMQ.

## Related work to read and cite

Deterministic simulation testing (FoundationDB, TigerBeetle, Antithesis), Jepsen, and research on learning-guided fault
injection and fuzzing. Search for these before M6, so the README says honestly what is new and what is not.
