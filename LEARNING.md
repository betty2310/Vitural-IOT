# Lab 1 — Understanding Checklist

Track of what Betty should master before this session ends. ✅ = demonstrated, not just nodded at.

## Stage 1 — The problem
- [ ] What problem does device **provisioning** solve? Why can't a device just start sending data?
- [ ] Why does ThingsBoard need an ACCESS_TOKEN per device at all? (identity, data routing, security)
- [ ] Why does the lab offer **two protocols** (MQTT and HTTP) for the same job — what tradeoff is being taught?
- [ ] The three exercises (provision → MQTT telemetry → HTTP telemetry) and how they chain together.

## Stage 2 — The solution & design decisions
- [ ] Provisioning flow over MQTT: username `provision`, publish `/provision/request`, subscribe `/provision/response`, extract `credentialsValue`. Why subscribe *before* publishing?
- [ ] Why the token is **persisted back into .env** (provision once, reuse identity — what would happen if we provisioned every run?)
- [ ] How MQTT authenticates (token = MQTT *username*) vs HTTP (token = part of the *URL*).
- [ ] Why both senders share a `Sender` interface, and how `TB_TRANSPORT` selects one at startup (strategy pattern: main doesn't care which protocol is behind the interface).
- [ ] Graceful shutdown: what `signal.NotifyContext` + `ctx.Done()` in the loop accomplish.
- [ ] Edge cases: provision timeout, non-SUCCESS status, HTTP non-200, MQTT auto-reconnect.

## Stage 3 — Broader context
- [ ] Where this sits in a real IoT architecture (device → transport → platform → dashboard).
- [ ] When you'd pick MQTT over HTTP in production (persistent connection, overhead, battery, firewalls).
- [ ] What "industry-standard Go layout" buys us (`cmd/` vs `internal/`, config isolation, interfaces for testability).
- [ ] Security: why `.env` is gitignored; what someone could do with a leaked access token.
